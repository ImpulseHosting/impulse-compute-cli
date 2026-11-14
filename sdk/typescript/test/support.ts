import { Api, Sandbox, Transport } from "../src/index.js";
import type { SandboxInfo } from "../src/index.js";

// A scripted fetch: each call takes the next answer, and is recorded.

export interface Call {
  method: string;
  url: URL;
  headers: Headers;
  body: Uint8Array | undefined;
  text: string;
  json: unknown;
}

export type Answer = Response | Error | ((call: Call, signal: AbortSignal | undefined) => Response | Promise<Response>);

export function scripted(...answers: Answer[]) {
  return routed({ "": answers });
}

/**
 * A fetch whose answers are queued by path: a call takes the next answer of the longest key its path ends with.
 * Calls made at once (input written while output is read) then meet their own answers, whatever their order.
 */
export function routed(routes: Record<string, Answer[]>) {
  const calls: Call[] = [];
  const keys = Object.keys(routes).sort((a, b) => b.length - a.length);
  const fetch = async (input: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const url = new URL(String(input));
    const headers = new Headers(init?.headers);
    const body = await bytesOf(init?.body);
    const text = body ? new TextDecoder().decode(body) : "";
    let json: unknown;
    try {
      json = text ? JSON.parse(text) : undefined;
    } catch {
      json = undefined;
    }
    const call: Call = { method: init?.method ?? "GET", url, headers, body, text, json };
    calls.push(call);
    const key = keys.find((k) => url.pathname.endsWith(k));
    const answer = key === undefined ? undefined : routes[key]?.shift();
    if (answer === undefined) {
      throw new Error(`no answer scripted for ${call.method} ${url.pathname}`);
    }
    if (answer instanceof Error) {
      throw answer;
    }
    const res = typeof answer === "function" ? await answer(call, init?.signal ?? undefined) : answer;
    return init?.signal ? abortable(res, init.signal) : res;
  };
  return { fetch: fetch as typeof globalThis.fetch, calls, left: () => Object.values(routes).reduce((n, q) => n + q.length, 0) };
}

/** A response whose body fails when signal aborts, as fetch's does. */
function abortable(res: Response, signal: AbortSignal): Response {
  if (!res.body) {
    return res;
  }
  const reader = res.body.getReader();
  const body = new ReadableStream<Uint8Array>({
    async pull(c) {
      const aborted = new Promise<never>((_, reject) => {
        if (signal.aborted) {
          reject(signal.reason);
        }
        signal.addEventListener("abort", () => reject(signal.reason), { once: true });
      });
      try {
        const { done, value } = await Promise.race([reader.read(), aborted]);
        if (done) {
          c.close();
        } else {
          c.enqueue(value);
        }
      } catch (err) {
        c.error(err);
        await reader.cancel(err).catch(() => undefined);
      }
    },
    cancel(reason) {
      return reader.cancel(reason);
    },
  });
  return new Response(body, { status: res.status, statusText: res.statusText, headers: res.headers });
}

async function bytesOf(body: unknown): Promise<Uint8Array | undefined> {
  if (body === undefined || body === null) {
    return undefined;
  }
  if (typeof body === "string") {
    return new TextEncoder().encode(body);
  }
  if (body instanceof Uint8Array) {
    return body;
  }
  if (body instanceof ArrayBuffer) {
    return new Uint8Array(body);
  }
  if (body instanceof ReadableStream) {
    return new Uint8Array(await new Response(body).arrayBuffer());
  }
  if (body instanceof Blob) {
    return new Uint8Array(await body.arrayBuffer());
  }
  throw new Error(`a body the script does not read: ${typeof body}`);
}

export function json(status: number, value: unknown, headers: Record<string, string> = {}): Response {
  return new Response(JSON.stringify(value), { status, headers: { "Content-Type": "application/json", ...headers } });
}

export function problem(status: number, code: string, extra: Record<string, unknown> = {}, headers: Record<string, string> = {}): Response {
  return new Response(JSON.stringify({ type: "about:blank", title: code.replace(/_/g, " "), status, code, ...extra }), {
    status,
    headers: { "Content-Type": "application/problem+json", ...headers },
  });
}

export function empty(status = 204): Response {
  return new Response(null, { status });
}

/** A response whose body is these chunks, then (cut) an error, (hang) nothing more ever, or its end. */
export function streamed(
  chunks: (string | Uint8Array)[],
  options: { cut?: boolean; hang?: boolean; status?: number; type?: string; onCancel?: () => void } = {},
): Response {
  const enc = new TextEncoder();
  const queue = chunks.map((ch) => (typeof ch === "string" ? enc.encode(ch) : ch));
  // A chunk a read: an error clears what is queued, so the cut comes only once every chunk is read.
  const body = new ReadableStream<Uint8Array>({
    pull(c) {
      const next = queue.shift();
      if (next !== undefined) {
        c.enqueue(next);
      } else if (options.hang) {
        return new Promise<void>(() => undefined);
      } else if (options.cut) {
        c.error(new TypeError("terminated"));
      } else {
        c.close();
      }
      return undefined;
    },
    cancel() {
      options.onCancel?.();
    },
  });
  return new Response(body, { status: options.status ?? 200, headers: { "Content-Type": options.type ?? "text/event-stream" } });
}

/** An SSE record of an exec stream. */
export function record(seq: number, stream: string, text: string): string {
  return `id: ${seq}\nevent: ${stream}\ndata: ${btoa(text)}\n\n`;
}

export function exitEvent(exec: Record<string, unknown>): string {
  return `event: exit\ndata: ${JSON.stringify(exec)}\n\n`;
}

/** A fetch that answers only when its call is aborted (with the abort's reason, as fetch rejects). */
export function hanging(): Answer {
  return (_call, signal) =>
    new Promise<Response>((_, reject) => {
      if (signal?.aborted) {
        reject(signal.reason);
        return;
      }
      signal?.addEventListener("abort", () => reject(signal.reason), { once: true });
    });
}

export const sandboxInfo = {
  id: "sbx_01jz0000000000000000000000",
  name: "demo",
  template: "base",
  state: "running",
  expires_at: "2026-11-01T12:00:00Z",
  created_at: "2026-11-01T11:00:00Z",
};

export function execInfo(extra: Record<string, unknown> = {}) {
  return { id: "exe_01jz0000000000000000000000", state: "running", created_at: "2026-11-01T11:00:00Z", ...extra };
}

/** A sandbox (sandboxInfo) whose calls go to fetch. */
export function sandbox(fetch: typeof globalThis.fetch, maxRetries = 2): Sandbox {
  const transport = new Transport({ apiKey: "ck_test", baseUrl: "https://api.test/compute/v1", fetch, maxRetries });
  return new Sandbox({ api: new Api(transport), transport }, sandboxInfo as SandboxInfo);
}
