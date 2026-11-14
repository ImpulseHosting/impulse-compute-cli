// Small helpers the SDK shares, on what Node 20, Deno and Bun all have.

/** A new random UUID. */
export function uuid(): string {
  return globalThis.crypto.randomUUID();
}

/** An environment variable, where the runtime lets a program read one. */
export function env(name: string): string | undefined {
  try {
    const g = globalThis as { process?: { env?: Record<string, string | undefined> }; Deno?: { env?: { get(n: string): string | undefined } } };
    return g.process?.env?.[name] ?? g.Deno?.env?.get(name) ?? undefined;
  } catch {
    return undefined; // Deno without --allow-env
  }
}

export function toBase64(bytes: Uint8Array): string {
  let s = "";
  for (let i = 0; i < bytes.length; i += 0x8000) {
    s += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  }
  return btoa(s);
}

export function fromBase64(text: string): Uint8Array {
  const s = atob(text);
  const out = new Uint8Array(s.length);
  for (let i = 0; i < s.length; i++) {
    out[i] = s.charCodeAt(i);
  }
  return out;
}

/** A Content-Digest header (RFC 9530) of bytes: their SHA-256. */
export async function contentDigest(bytes: Uint8Array): Promise<string> {
  const sum = await globalThis.crypto.subtle.digest("SHA-256", bytes as Uint8Array<ArrayBuffer>);
  return `sha-256=:${toBase64(new Uint8Array(sum))}:`;
}

/** A duration as the API writes one: a string such as "30m" as it is, a number of milliseconds as whole seconds. */
export function duration(value: string | number | undefined): string | undefined {
  if (value === undefined || typeof value === "string") {
    return value;
  }
  if (!Number.isFinite(value) || value < 0) {
    throw new RangeError(`a duration is milliseconds, at least 0: ${value}`);
  }
  return `${Math.ceil(value / 1000)}s`;
}

/** Whole seconds of a number of milliseconds, at least 1. */
export function seconds(ms: number | undefined): number | undefined {
  if (ms === undefined) {
    return undefined;
  }
  if (!Number.isFinite(ms) || ms <= 0) {
    throw new RangeError(`a timeout is milliseconds, more than 0: ${ms}`);
  }
  return Math.max(1, Math.ceil(ms / 1000));
}

/** An RFC 3339 time as a Date. */
export function time(value: string): Date;
export function time(value: string | null | undefined): Date | undefined;
export function time(value: string | null | undefined): Date | undefined {
  return value ? new Date(value) : undefined;
}

/** A signal that aborts when any of signals does (AbortSignal.any where the runtime has it, so nothing is left
 * listening on a long-lived signal). */
export function anySignal(signals: (AbortSignal | undefined)[]): AbortSignal | undefined {
  const list = signals.filter((s): s is AbortSignal => s !== undefined);
  if (list.length <= 1) {
    return list[0];
  }
  const any = (AbortSignal as unknown as { any?: (s: AbortSignal[]) => AbortSignal }).any;
  if (typeof any === "function") {
    return any.call(AbortSignal, list);
  }
  const ctl = new AbortController();
  for (const s of list) {
    if (s.aborted) {
      ctl.abort(s.reason);
      break;
    }
    s.addEventListener("abort", () => ctl.abort(s.reason), { once: true });
  }
  return ctl.signal;
}

/** Waits ms, or until signal aborts (rejecting with its reason). */
export function sleep(ms: number, signal?: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(signal.reason);
      return;
    }
    const onAbort = () => {
      clearTimeout(timer);
      reject(signal?.reason);
    };
    const timer = setTimeout(() => {
      signal?.removeEventListener("abort", onAbort);
      resolve();
    }, Math.max(0, ms));
    signal?.addEventListener("abort", onAbort, { once: true });
  });
}

/** The wait before retry number attempt (from 1): 0.5 s doubling, with jitter, at most 8 s. */
export function backoff(attempt: number): number {
  const base = Math.min(8000, 500 * 2 ** Math.max(0, attempt - 1));
  return Math.min(8000, base * (0.75 + Math.random() * 0.5));
}

/** Thrown by a read that saw no bytes for too long. */
export class IdleError extends Error {
  constructor(ms: number) {
    super(`nothing arrived for ${Math.round(ms / 1000)} s`);
    this.name = "IdleError";
  }
}

/** One read of reader, given up (IdleError) after ms without bytes; ms of 0 waits as long as it takes. */
export function readWithin<T>(reader: ReadableStreamDefaultReader<T>, ms: number): ReturnType<ReadableStreamDefaultReader<T>["read"]> {
  if (!(ms > 0)) {
    return reader.read();
  }
  let timer: ReturnType<typeof setTimeout> | undefined;
  const idle = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new IdleError(ms)), ms);
  });
  return Promise.race([reader.read(), idle]).finally(() => clearTimeout(timer));
}

/** A body read to its end, given up (IdleError) after idleMs without bytes. */
export async function readAll(body: ReadableStream<Uint8Array>, idleMs: number): Promise<Uint8Array> {
  const reader = body.getReader();
  const parts: Uint8Array[] = [];
  let size = 0;
  try {
    for (;;) {
      const { done, value } = await readWithin(reader, idleMs);
      if (done) {
        break;
      }
      parts.push(value);
      size += value.length;
    }
  } catch (err) {
    await reader.cancel().catch(() => undefined);
    throw err;
  }
  if (parts.length === 1) {
    return parts[0] as Uint8Array;
  }
  const out = new Uint8Array(size);
  let at = 0;
  for (const p of parts) {
    out.set(p, at);
    at += p.length;
  }
  return out;
}
