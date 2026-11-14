import { ComputeConnectionError, ComputeError, ImpulseComputeError } from "./errors.js";
import type { Problem } from "./generated.js";
import { anySignal, backoff, env, sleep, uuid } from "./util.js";
import { VERSION } from "./version.js";

/** The Compute API's public address. */
export const DEFAULT_BASE_URL = "https://api.impulse.host/compute/v1";

/** How the client reaches the API. */
export interface ClientOptions {
  /** The API key (`COMPUTE_API_KEY` when not given). */
  apiKey?: string;
  /** The API's base URL (`COMPUTE_API_URL` when not given, else the public API). */
  baseUrl?: string;
  /** How long a call waits for its answer, in milliseconds. Default: 60000. */
  timeoutMs?: number;
  /** How many times a call that failed for a passing reason is tried again. Default: 2. */
  maxRetries?: number;
  /** A `fetch` to use in place of the runtime's own. */
  fetch?: typeof fetch;
  /** Headers sent with every call. */
  headers?: Record<string, string>;
}

/** Options for one call. */
export interface RequestOptions {
  /**
   * The Idempotency-Key of a call that changes something: the same key applies the change once. A fresh one is made
   * for each call otherwise, and kept across that call's retries.
   */
  idempotencyKey?: string;
  /** Headers to send with this call. */
  headers?: Record<string, string>;
  /** How long this call waits for its answer, in milliseconds (a stream's or a file's, for its first bytes); 0 waits as
   * long as it takes. */
  timeoutMs?: number;
  /** Cancels the call. */
  signal?: AbortSignal;
  /** Retries for this call, in place of the client's. */
  maxRetries?: number;
}

/** A body of bytes: text is sent as UTF-8. A stream is sent once, never retried. */
export type BinaryBody = string | Uint8Array | ArrayBuffer | Blob | ReadableStream<Uint8Array>;

/** One operation's call, as the generated client describes it. */
export interface RequestSpec {
  operation: string;
  method: string;
  path: string;
  query: object | undefined;
  body: unknown;
  bodyKind: "none" | "json" | "binary";
  mutation: boolean;
  /** json and operation: a parsed answer; empty: none; raw: the response itself, to read. */
  result: "json" | "empty" | "raw" | "operation";
  headers: Record<string, string | undefined> | undefined;
}

const retryStatuses = new Set([429, 502, 503, 504]);
const maxRetryAfterMs = 60_000;

/** Sends the API's calls: authentication, request IDs, idempotency keys, retries and errors. */
export class Transport {
  readonly baseUrl: string;
  readonly timeoutMs: number;
  readonly maxRetries: number;
  readonly #apiKey: string;
  readonly #fetch: typeof fetch;
  readonly #headers: Record<string, string>;

  constructor(options: ClientOptions = {}) {
    const apiKey = options.apiKey ?? env("COMPUTE_API_KEY");
    if (!apiKey) {
      throw new ImpulseComputeError("no API key: pass apiKey, or set COMPUTE_API_KEY");
    }
    this.#apiKey = apiKey;
    this.baseUrl = (options.baseUrl ?? env("COMPUTE_API_URL") ?? DEFAULT_BASE_URL).replace(/\/+$/, "");
    this.timeoutMs = options.timeoutMs ?? 60_000;
    this.maxRetries = options.maxRetries ?? 2;
    this.#fetch = options.fetch ?? globalThis.fetch.bind(globalThis);
    this.#headers = { ...options.headers };
  }

  /** The URL of path, with its query (absent and null values left out). */
  url(path: string, query?: object): string {
    let url = this.baseUrl + path;
    if (query) {
      const qs = new URLSearchParams();
      for (const [k, v] of Object.entries(query)) {
        if (v !== undefined && v !== null) {
          qs.append(k, String(v));
        }
      }
      const s = qs.toString();
      if (s) {
        url += `?${s}`;
      }
    }
    return url;
  }

  /** Makes a call, retrying what may be retried, and answers as spec.result says. */
  async request(spec: RequestSpec, options: RequestOptions = {}): Promise<unknown> {
    const url = this.url(spec.path, spec.query);
    const requestId = uuid();
    const headers = new Headers(this.#headers);
    headers.set("Authorization", `Bearer ${this.#apiKey}`);
    headers.set("X-Request-Id", requestId);
    headers.set("User-Agent", `impulse-compute-typescript/${VERSION}`);
    if (spec.result !== "raw") {
      headers.set("Accept", "application/json");
    }
    if (spec.mutation) {
      headers.set("Idempotency-Key", options.idempotencyKey ?? uuid());
    }
    for (const [k, v] of Object.entries(spec.headers ?? {})) {
      if (v !== undefined) {
        headers.set(k, v);
      }
    }
    let body: BinaryBody | undefined;
    let once = false;
    if (spec.bodyKind === "json" && spec.body !== undefined) {
      body = JSON.stringify(spec.body);
      headers.set("Content-Type", "application/json");
    } else if (spec.bodyKind === "binary") {
      body = spec.body as BinaryBody;
      once = isStream(body);
      headers.set("Content-Type", "application/octet-stream");
    }
    for (const [k, v] of Object.entries(options.headers ?? {})) {
      headers.set(k, v);
    }
    const maxRetries = once ? 0 : (options.maxRetries ?? this.maxRetries);
    const timeoutMs = options.timeoutMs ?? this.timeoutMs;
    const init: RequestInit & { duplex?: "half" } = { method: spec.method, headers, body: body as RequestInit["body"] };
    if (once) {
      init.duplex = "half";
    }

    for (let attempt = 1; ; attempt++) {
      const t = deadline(timeoutMs, options.signal);
      let res: Response;
      try {
        res = await this.#fetch(url, { ...init, signal: t.signal });
      } catch (err) {
        t.clear();
        if (options.signal?.aborted) {
          throw options.signal.reason;
        }
        const failure = new ComputeConnectionError(
          t.timedOut() ? `${spec.operation}: no answer within ${timeoutMs} ms` : `${spec.operation}: ${message(err)}`,
          { cause: err, requestId, attempts: attempt, timedOut: t.timedOut() },
        );
        if (attempt > maxRetries) {
          throw failure;
        }
        await sleep(backoff(attempt), options.signal);
        continue;
      }
      if (res.ok && spec.result === "raw") {
        t.clear(); // the caller reads the body, for as long as it takes
        return res;
      }
      if (res.ok) {
        let text: string;
        try {
          text = await res.text();
        } catch (err) {
          t.clear();
          if (options.signal?.aborted) {
            throw options.signal.reason;
          }
          // The answer was cut: the call is safe to make again (a change, by its idempotency key).
          const failure = new ComputeConnectionError(
            t.timedOut() ? `${spec.operation}: the answer did not arrive within ${timeoutMs} ms` : `${spec.operation}: the answer was cut: ${message(err)}`,
            { cause: err, requestId, attempts: attempt, timedOut: t.timedOut() },
          );
          if (attempt > maxRetries) {
            throw failure;
          }
          await sleep(backoff(attempt), options.signal);
          continue;
        }
        t.clear();
        if (spec.result === "empty") {
          return undefined;
        }
        try {
          return JSON.parse(text) as unknown;
        } catch {
          throw unexpected(res, requestId, attempt, text);
        }
      }
      let error: ComputeError;
      try {
        error = await errorOf(res, requestId, attempt);
      } finally {
        t.clear();
      }
      const wait = retryWait(res, error, attempt);
      if (attempt > maxRetries || wait === undefined) {
        throw error;
      }
      await sleep(wait, options.signal);
    }
  }
}

/** How long to wait before retrying an error answer, or undefined when it is not retried. */
function retryWait(res: Response, error: ComputeError, attempt: number): number | undefined {
  const marked = error.problem?.retryable;
  if (marked === false || (!marked && !retryStatuses.has(res.status))) {
    return undefined;
  }
  let after: number | undefined;
  const h = res.headers.get("Retry-After");
  if (h !== null && h.trim() !== "") {
    const n = Number(h);
    if (Number.isFinite(n) && n >= 0) {
      after = n * 1000;
    } else if (!Number.isNaN(Date.parse(h))) {
      after = Math.max(0, Date.parse(h) - Date.now());
    }
  }
  if (after === undefined && error.retryAfter !== undefined) {
    after = error.retryAfter * 1000;
  }
  if (after === undefined) {
    return backoff(attempt);
  }
  // A wait past a minute is the caller's to make: the error says how long.
  return after <= maxRetryAfterMs ? after : undefined;
}

async function errorOf(res: Response, requestId: string, attempts: number): Promise<ComputeError> {
  let text = "";
  try {
    text = await res.text();
  } catch {
    // Cut: the status says what there is to say.
  }
  if (/json/i.test(res.headers.get("Content-Type") ?? "")) {
    try {
      const p = JSON.parse(text) as unknown;
      if (isProblem(p)) {
        return ComputeError.fromProblem(p, res.status, res.headers.get("X-Request-Id") ?? requestId, attempts);
      }
    } catch {
      // Not JSON after all.
    }
  }
  return unexpected(res, requestId, attempts, text);
}

function unexpected(res: Response, requestId: string, attempts: number, text: string): ComputeError {
  const snippet = text.replace(/\s+/g, " ").trim().slice(0, 200);
  return new ComputeError({
    status: res.status,
    code: "unexpected_response",
    title: `an answer that is not the API's (${res.status} ${res.statusText})`.trim(),
    detail: snippet ? `an answer that is not the API's (${res.status}): ${snippet}` : undefined,
    requestId: res.headers.get("X-Request-Id") ?? requestId,
    retryable: retryStatuses.has(res.status),
    attempts,
  });
}

function isProblem(v: unknown): v is Problem {
  return typeof v === "object" && v !== null && typeof (v as Problem).code === "string" && typeof (v as Problem).title === "string";
}

function isStream(body: unknown): boolean {
  return typeof ReadableStream !== "undefined" && body instanceof ReadableStream;
}

function message(err: unknown): string {
  if (err instanceof Error) {
    const cause = (err as { cause?: unknown }).cause;
    return cause instanceof Error && cause.message ? `${err.message} (${cause.message})` : err.message;
  }
  return String(err);
}

/** An abort signal for one attempt: the caller's, and a timer. */
function deadline(ms: number, outer: AbortSignal | undefined) {
  const timer = new AbortController();
  let timedOut = false;
  const id =
    ms > 0 && Number.isFinite(ms)
      ? setTimeout(() => {
          timedOut = true;
          timer.abort(new DOMException(`no answer within ${ms} ms`, "TimeoutError"));
        }, ms)
      : undefined;
  return {
    signal: anySignal([outer, timer.signal]) as AbortSignal,
    timedOut: () => timedOut,
    /** Stops the timer; the caller's signal still cancels. */
    clear() {
      clearTimeout(id);
    },
  };
}
