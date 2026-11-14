import type { CallOptions } from "./commands.js";
import type { Context } from "./context.js";
import { ComputeConnectionError, ComputeError } from "./errors.js";
import type { FileEntry } from "./generated.js";
import type { BinaryBody } from "./transport.js";
import { backoff, contentDigest, readAll, sleep, time } from "./util.js";

/** A file, directory or link in a sandbox. */
export interface FileInfo {
  name: string;
  /** Its absolute path. */
  path: string;
  type: FileEntry["type"];
  size: number;
  /** Its permission bits (for example 0o644). */
  mode: number;
  uid: number;
  gid: number;
  owner: string;
  group: string;
  modifiedAt: Date;
  /** Where a symlink points. */
  symlinkTarget: string | null;
}

/** A directory's entries, sorted by name. */
export interface Listing {
  /** The directory's absolute path. */
  path: string;
  entries: FileInfo[];
  /** Entries left out: names that are not UTF-8. */
  unlisted: number;
  /** The directory has more entries than are listed (over 100,000). */
  partial: boolean;
}

export interface FileOptions extends CallOptions {
  /** The sandbox user to act as (the sandbox's own when absent). */
  user?: string;
}

/** The files of one sandbox. */
export class Files {
  readonly #ctx: Context;
  readonly #sandbox: string;

  constructor(ctx: Context, sandbox: string) {
    this.#ctx = ctx;
    this.#sandbox = sandbox;
  }

  /** A file's bytes. A transfer cut short (the file replaced while it was read, a connection lost) is tried again. */
  async read(path: string, options: FileOptions = {}): Promise<Uint8Array> {
    const idle = options.requestTimeoutMs ?? this.#ctx.transport.timeoutMs;
    for (let attempt = 1; ; attempt++) {
      const res = await this.#ctx.api.readFile(this.#sandbox, { path, user: options.user }, request(options));
      try {
        return res.body ? await readAll(res.body, idle) : new Uint8Array(await res.arrayBuffer());
      } catch (err) {
        if (options.signal?.aborted) {
          throw options.signal.reason;
        }
        if (attempt > this.#ctx.transport.maxRetries) {
          throw new ComputeConnectionError(`reading ${path}: the transfer was cut`, {
            cause: err,
            requestId: res.headers.get("X-Request-Id") ?? undefined,
            attempts: attempt,
          });
        }
        await sleep(backoff(attempt), options.signal);
      }
    }
  }

  /** A file's text, as UTF-8 (invalid bytes replaced). */
  async readText(path: string, options: FileOptions = {}): Promise<string> {
    return new TextDecoder().decode(await this.read(path, options));
  }

  /** A file's bytes as a stream, to read as they arrive (a transfer cut short is the reader's to retry). */
  async readStream(path: string, options: FileOptions = {}): Promise<ReadableStream<Uint8Array>> {
    const res = await this.#ctx.api.readFile(this.#sandbox, { path, user: options.user }, request(options));
    return res.body ?? new Blob([]).stream();
  }

  /**
   * Writes a file whole, replacing it: a reader never sees half of it. Missing directories are made. Text is
   * written as UTF-8. Text and bytes carry their SHA-256, so the sandbox refuses a body changed on the way; a stream
   * is sent as it comes, once.
   */
  async write(path: string, data: BinaryBody, options: FileOptions & { timeoutMs?: number } = {}): Promise<void> {
    // An upload takes as long as it takes unless timeoutMs bounds it: the sandbox gives up on one that stops arriving.
    let body: BinaryBody = data;
    let digest: string | undefined;
    if (typeof data === "string") {
      body = new TextEncoder().encode(data);
    } else if (data instanceof ArrayBuffer) {
      body = new Uint8Array(data);
    } else if (typeof Blob !== "undefined" && data instanceof Blob) {
      body = new Uint8Array(await data.arrayBuffer());
    }
    if (body instanceof Uint8Array) {
      digest = await contentDigest(body);
    }
    await this.#ctx.api.writeFile(this.#sandbox, { path, user: options.user }, body, {
      contentDigest: digest,
      timeoutMs: options.timeoutMs ?? 0,
      signal: options.signal,
    });
  }

  /** A directory's entries (following the path when it is a symlink). */
  async list(path: string, options: FileOptions = {}): Promise<Listing> {
    const r = await this.#ctx.api.listFiles(this.#sandbox, { path, user: options.user }, request(options));
    return { path: r.path, entries: r.entries.map(info), unlisted: r.unlisted, partial: r.partial };
  }

  /** What is at a path (a symlink itself, with its target). */
  async stat(path: string, options: FileOptions = {}): Promise<FileInfo> {
    return info(await this.#ctx.api.statFile(this.#sandbox, { path, user: options.user }, request(options)));
  }

  /** Whether anything is at a path. */
  async exists(path: string, options: FileOptions = {}): Promise<boolean> {
    try {
      await this.stat(path, options);
      return true;
    } catch (err) {
      const reason = err instanceof ComputeError ? err.pathReason() : undefined;
      if (reason === "not_found" || reason === "not_a_directory") {
        return false;
      }
      throw err;
    }
  }

  /** Removes a file or a symlink (not what it names), or with recursive a directory and everything in it. */
  async remove(path: string, options: FileOptions & { recursive?: boolean } = {}): Promise<void> {
    await this.#ctx.api.deleteFile(this.#sandbox, { path, user: options.user, recursive: options.recursive }, request(options));
  }

  /** Makes a directory, and its missing parents unless parents is false; false when it was there already. */
  async mkdir(path: string, options: FileOptions & { parents?: boolean } = {}): Promise<boolean> {
    const r = await this.#ctx.api.makeDirectory(this.#sandbox, { path, user: options.user, parents: options.parents }, request(options));
    return r.created;
  }

  /** Moves a file or directory. One already at the destination is replaced, unless overwrite is false. */
  async rename(from: string, to: string, options: FileOptions & { overwrite?: boolean } = {}): Promise<void> {
    await this.#ctx.api.renameFile(this.#sandbox, { from, to, user: options.user, overwrite: options.overwrite }, request(options));
  }
}

function info(e: FileEntry): FileInfo {
  return {
    name: e.name,
    path: e.path,
    type: e.type,
    size: e.size_bytes,
    mode: e.mode,
    uid: e.uid,
    gid: e.gid,
    owner: e.owner,
    group: e.group,
    modifiedAt: time(e.modified_at),
    symlinkTarget: e.symlink_target,
  };
}

function request(options: CallOptions) {
  return { timeoutMs: options.requestTimeoutMs, signal: options.signal };
}
