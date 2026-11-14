import type { Context } from "./context.js";
import { CommandExitError, ComputeConnectionError, ComputeError, DisconnectedError, statusOf } from "./errors.js";
import type { ExecCreate, ExecSession, ExecSignal } from "./generated.js";
import { readEvents } from "./sse.js";
import { anySignal, backoff, fromBase64, seconds, sleep, toBase64 } from "./util.js";

/** A signal a command can be sent. */
export type Signal = ExecSignal["signal"];

/** A finished command. */
export interface CommandResult {
  /** Its exit status: null when a signal ended it, or it had not ended. */
  exitCode: number | null;
  /** Its standard output, as UTF-8 text (up to 1 MiB; a terminal's output is here too). */
  stdout: string;
  /** Its standard error (up to 1 MiB). */
  stderr: string;
  /** How it ended: `exited`, `timed_out`, `killed`, `failed` or `lost`. */
  state: ExecSession["state"];
  /** The signal that ended it (KILL for a timeout). */
  signal: string | null;
  /** Output was missed, or there was more than was kept. */
  truncated: boolean;
  /** The command as the API last showed it. */
  exec: ExecSession;
}

/** What a command's output stream carries. */
export type CommandEvent =
  | { type: "stdout" | "stderr"; data: Uint8Array; seq: number }
  | { type: "gap"; afterSeq: number; nextSeq: number }
  | { type: "exit"; exec: ExecSession };

/** Options for a call the SDK makes. */
export interface CallOptions {
  /** Cancels it. */
  signal?: AbortSignal;
  /** How long each of its requests waits for an answer, in milliseconds. */
  requestTimeoutMs?: number;
}

export interface CommandOptions extends CallOptions {
  /** The working directory: absolute, or relative to the user's home (the default). */
  cwd?: string;
  env?: Record<string, string>;
  /** A user of the sandbox, by name or ID (the sandbox's own when absent). */
  user?: string;
  /** How long the command may run, in milliseconds, before it is killed. Default: 300000. */
  timeoutMs?: number;
  /** Called with each piece of standard output (a terminal's output too), as it arrives. */
  onStdout?: (text: string) => void;
  /** Called with each piece of standard error, as it arrives. */
  onStderr?: (text: string) => void;
}

export interface RunOptions extends CommandOptions {
  /** Written to the command's standard input, which is then closed. */
  stdin?: string | Uint8Array;
  /** Throw CommandExitError unless the command exits 0. */
  check?: boolean;
}

export interface StartOptions extends CommandOptions {
  /** Keep standard input open, for sendStdin. */
  stdin?: boolean;
  /** Run it on a terminal (of this size, else 24 rows by 80 columns). */
  tty?: boolean | { rows: number; cols: number };
}

/** Output kept of each stream for a result, as the API keeps for a command that waits. */
const keep = 1 << 20;
/** The most one write of input carries. */
const maxInput = 512 << 10;
/** How long an output stream may be quiet (the API sends a keep-alive well within it) before it is resumed. */
const idleMs = 90_000;
/** The API's longest wait for a command, in seconds. */
const maxWait = 3600;
/**
 * How long past a command's timeout the API may take to answer a start that waits, in seconds: resuming a suspended
 * sandbox, reaching its guest, and its grace for the output.
 */
const waitGrace = 150;
/** Codes of a stream's error event that resuming it cannot mend. */
const final = new Set(["unauthenticated", "permission_denied", "resource_not_found"]);

/** Commands run in one sandbox. */
export class Commands {
  readonly #ctx: Context;
  readonly #sandbox: string;

  constructor(ctx: Context, sandbox: string) {
    this.#ctx = ctx;
    this.#sandbox = sandbox;
  }

  /**
   * Runs a command to its end. A string runs under `/bin/sh -c`, an array as it is. Without callbacks or input it is
   * one call that waits; with them, the command's output is read as it comes. A non-zero exit is the result's to say,
   * unless check asks for CommandExitError.
   */
  async run(cmd: string | string[], options: RunOptions = {}): Promise<CommandResult> {
    const timeout = seconds(options.timeoutMs);
    let result: CommandResult;
    if (!options.onStdout && !options.onStderr && options.stdin === undefined && (timeout ?? 300) <= maxWait) {
      const t = timeout ?? 300;
      const exec = await this.#ctx.api.startExec(
        this.#sandbox,
        { ...this.#create(cmd, options), wait: true, timeout_seconds: timeout },
        // The answer comes when the command ends: up to its timeout, and what the API may take besides.
        { timeoutMs: Math.max(options.requestTimeoutMs ?? this.#ctx.transport.timeoutMs, (t + waitGrace) * 1000), signal: options.signal },
      );
      // An answer without output is a retry's: its first attempt read the output.
      const lost = exec.stdout == null && exec.stderr == null;
      result = {
        exitCode: exec.exit_code ?? null,
        stdout: exec.stdout ?? "",
        stderr: exec.stderr ?? "",
        state: exec.state,
        signal: exec.signal ?? null,
        truncated: (exec.truncated ?? false) || lost,
        exec,
      };
    } else {
      const input = options.stdin;
      const handle = await this.start(cmd, { ...options, stdin: input !== undefined });
      if (input === undefined) {
        result = await handle.wait();
      } else {
        // The input is written while the output is read. A read that fails stops the writing; input that cannot be
        // written whole ends the command, rather than leave it waiting for the rest.
        const stop = new AbortController();
        const writeOptions = { signal: anySignal([options.signal, stop.signal]), requestTimeoutMs: options.requestTimeoutMs };
        let failed: unknown;
        const writing = (async () => {
          try {
            await handle.sendStdin(input, writeOptions);
            await handle.closeStdin(writeOptions);
          } catch (err) {
            if (stop.signal.aborted || (err instanceof ComputeError && err.code === "lifecycle_conflict")) {
              return; // the read failed, or the command ended or closed its input: its result says how
            }
            failed = err;
            await handle.kill("KILL").catch(() => undefined);
          }
        })();
        try {
          result = await handle.wait();
        } catch (err) {
          stop.abort(err);
          throw err;
        }
        await writing;
        if (failed !== undefined) {
          throw failed;
        }
      }
    }
    if (options.check && (result.state !== "exited" || result.exitCode !== 0)) {
      throw new CommandExitError(result);
    }
    return result;
  }

  /** Starts a command and returns at once, with a handle to read its output, write its input and signal it. */
  async start(cmd: string | string[], options: StartOptions = {}): Promise<CommandHandle> {
    const tty = options.tty;
    const exec = await this.#ctx.api.startExec(
      this.#sandbox,
      {
        ...this.#create(cmd, options),
        stdin: options.stdin || undefined,
        tty: tty ? true : undefined,
        tty_size: typeof tty === "object" ? tty : undefined,
        timeout_seconds: seconds(options.timeoutMs),
      },
      { timeoutMs: options.requestTimeoutMs, signal: options.signal },
    );
    return new CommandHandle(this.#ctx, this.#sandbox, exec, options);
  }

  /** A handle on a command already started (by its ID), to read the rest of its output. */
  async connect(exec: string, options: CommandOptions = {}): Promise<CommandHandle> {
    const e = await this.#ctx.api.getExec(this.#sandbox, exec, { timeoutMs: options.requestTimeoutMs, signal: options.signal });
    return new CommandHandle(this.#ctx, this.#sandbox, e, options);
  }

  #create(cmd: string | string[], options: CommandOptions): ExecCreate {
    const command = typeof cmd === "string" ? ["/bin/sh", "-c", cmd] : [...cmd];
    if (command.length === 0) {
      throw new RangeError("a command needs at least a program to run");
    }
    return { command, cwd: options.cwd, env: options.env, user: options.user };
  }
}

/**
 * A running command. Its output is read once: iterate the handle for its events, or wait() for its result (which
 * holds whatever the iteration saw too). A stream cut short is resumed after the last record read; output missed
 * meanwhile marks the result truncated. Reading the output resumes the sandbox if it was suspended, as any call that
 * reaches the sandbox does.
 */
export class CommandHandle implements AsyncIterable<CommandEvent> {
  /** The command's ID. */
  readonly id: string;
  readonly #ctx: Context;
  readonly #sandbox: string;
  readonly #options: CommandOptions;
  #exec: ExecSession;
  #last = 0;
  #done = false;
  #stream: AsyncGenerator<CommandEvent> | undefined;
  /** Stops the stream being read (disconnect). */
  #abort: AbortController | undefined;
  /** Counts disconnects: a read begun before one ends with DisconnectedError. */
  #epoch = 0;
  #queue: Promise<unknown> = Promise.resolve();
  #result: Promise<CommandResult> | undefined;
  readonly #out = { stdout: new Kept(), stderr: new Kept() };
  readonly #text = { stdout: new TextDecoder(), stderr: new TextDecoder() };
  #gap = false;

  constructor(ctx: Context, sandbox: string, exec: ExecSession, options: CommandOptions) {
    this.id = exec.id;
    this.#ctx = ctx;
    this.#sandbox = sandbox;
    this.#exec = exec;
    this.#options = options;
  }

  /** The command as last seen. */
  get exec(): ExecSession {
    return this.#exec;
  }

  /** The command's output events, as they arrive. Leaving the loop early keeps the stream open for wait(). */
  [Symbol.asyncIterator](): AsyncIterator<CommandEvent> {
    return {
      next: () => this.#pull(this.#epoch),
      return: async () => ({ done: true, value: undefined }),
    };
  }

  /**
   * Stops reading the command's output (the command runs on): a wait() or iteration under way ends with
   * DisconnectedError. A later read resumes after the last record read; output sent meanwhile on the stream that was
   * stopped is missed, and marks the result truncated.
   */
  async disconnect(): Promise<void> {
    this.#epoch++;
    const stream = this.#stream;
    const stop = this.#abort;
    this.#stream = undefined;
    this.#abort = undefined;
    stop?.abort(new DisconnectedError());
    // A stream no read is waiting on closes now; one being read closes as its read fails.
    void stream?.return(undefined).catch(() => undefined);
  }

  /** Reads the command's output to its end and returns its result. */
  wait(): Promise<CommandResult> {
    if (this.#result) {
      return this.#result;
    }
    const epoch = this.#epoch;
    const result = (async () => {
      for (;;) {
        const r = await this.#pull(epoch);
        if (r.done) {
          break;
        }
      }
      const exec = this.#exec;
      return {
        exitCode: exec.exit_code ?? null,
        stdout: this.#out.stdout.text(),
        stderr: this.#out.stderr.text(),
        state: exec.state,
        signal: exec.signal ?? null,
        truncated: this.#gap || this.#out.stdout.capped || this.#out.stderr.capped,
        exec,
      };
    })();
    // A wait that failed may be tried again: it resumes after the last record read.
    this.#result = result;
    result.catch(() => {
      if (this.#result === result) {
        this.#result = undefined;
      }
    });
    return result;
  }

  /** Sends the command's process group a signal. Default: KILL. */
  async kill(signal: Signal = "KILL", options: CallOptions = {}): Promise<void> {
    await this.#ctx.api.signalExec(this.#sandbox, this.id, { signal }, request(options));
  }

  /** Writes to the command's standard input (it must have been started with stdin), all of it. */
  async sendStdin(data: string | Uint8Array, options: CallOptions = {}): Promise<void> {
    const bytes = typeof data === "string" ? new TextEncoder().encode(data) : data;
    let at = 0;
    let stalls = 0;
    while (at < bytes.length) {
      const chunk = bytes.subarray(at, Math.min(at + maxInput, bytes.length));
      const r = await this.#ctx.api.writeExecInput(this.#sandbox, this.id, { data: toBase64(chunk) }, request(options));
      at += r.accepted;
      // The command took less than was sent while it stopped reading: the rest goes again.
      stalls = r.accepted > 0 ? 0 : stalls + 1;
      if (stalls > 0) {
        await sleep(Math.min(2000, 100 * 2 ** stalls), options.signal);
      }
    }
  }

  /** Closes the command's standard input. */
  async closeStdin(options: CallOptions = {}): Promise<void> {
    await this.#ctx.api.writeExecInput(this.#sandbox, this.id, { close: true }, request(options));
  }

  /** Resizes the command's terminal. */
  async resize(rows: number, cols: number, options: CallOptions = {}): Promise<void> {
    await this.#ctx.api.resizeExec(this.#sandbox, this.id, { rows, cols }, request(options));
  }

  #pull(epoch: number): Promise<IteratorResult<CommandEvent>> {
    const next = this.#queue.then(async () => {
      if (this.#done) {
        return { done: true, value: undefined } as IteratorResult<CommandEvent>;
      }
      if (epoch !== this.#epoch) {
        throw new DisconnectedError();
      }
      if (!this.#stream) {
        this.#abort = new AbortController();
        this.#stream = this.#read(this.#abort.signal);
      }
      const stream = this.#stream;
      let r: IteratorResult<CommandEvent>;
      try {
        r = await stream.next();
      } catch (err) {
        if (this.#stream === stream) {
          this.#stream = undefined; // a later read starts a new stream, after the last record seen
          this.#abort = undefined;
        }
        throw err;
      }
      if (r.done) {
        throw new DisconnectedError(); // only a disconnect ends the stream before the command's exit
      }
      this.#apply(r.value);
      if (r.value.type === "exit") {
        // The command ended: let go of its stream now.
        this.#stream = undefined;
        this.#abort = undefined;
        await stream.return(undefined);
      }
      return r;
    });
    this.#queue = next.catch(() => undefined);
    return next;
  }

  #apply(ev: CommandEvent): void {
    switch (ev.type) {
      case "stdout":
      case "stderr": {
        this.#out[ev.type].add(ev.data);
        const text = this.#text[ev.type].decode(ev.data, { stream: true });
        const cb = ev.type === "stdout" ? this.#options.onStdout : this.#options.onStderr;
        if (text && cb) {
          cb(text);
        }
        break;
      }
      case "gap":
        this.#gap = true;
        break;
      case "exit": {
        this.#exec = ev.exec;
        this.#done = true;
        for (const k of ["stdout", "stderr"] as const) {
          const rest = this.#text[k].decode();
          const cb = k === "stdout" ? this.#options.onStdout : this.#options.onStderr;
          if (rest && cb) {
            cb(rest);
          }
        }
        break;
      }
    }
  }

  /** The output stream, resumed after the last record seen while the command runs, until stop aborts. */
  async *#read(stop: AbortSignal): AsyncGenerator<CommandEvent> {
    const signal = anySignal([this.#options.signal, stop]) as AbortSignal;
    let failures = 0;
    for (;;) {
      const began = Date.now();
      let progressed = false;
      let cut: unknown;
      const res = await this.#ctx.api.streamExecOutput(this.#sandbox, this.id, {
        lastEventId: this.#last > 0 ? String(this.#last) : undefined,
        timeoutMs: this.#options.requestTimeoutMs,
        signal,
      });
      try {
        if (!res.body) {
          throw new Error("the output stream had no body");
        }
        for await (const ev of readEvents(res.body, idleMs)) {
          if (ev.event === "exit") {
            yield { type: "exit", exec: JSON.parse(ev.data) as ExecSession };
            return;
          }
          if (ev.event === "gap") {
            const g = JSON.parse(ev.data) as { after_seq: number; next_seq: number };
            yield { type: "gap", afterSeq: g.after_seq, nextSeq: g.next_seq };
            continue;
          }
          if (ev.event === "error") {
            const e = JSON.parse(ev.data) as { code: string; message: string };
            cut = new ComputeError({
              status: statusOf(e.code),
              code: e.code as ComputeError["code"],
              title: "the output stream ended early",
              detail: e.message,
              requestId: res.headers.get("X-Request-Id") ?? undefined,
            });
            break;
          }
          if (ev.event === "stdout" || ev.event === "stderr" || ev.event === "tty") {
            const seq = Number(ev.id);
            if (!(seq > this.#last)) {
              continue; // read already
            }
            this.#last = seq;
            progressed = true;
            yield { type: ev.event === "stderr" ? "stderr" : "stdout", data: fromBase64(ev.data), seq };
          }
        }
      } catch (err) {
        if (signal.aborted) {
          throw signal.reason;
        }
        cut = new ComputeConnectionError("the output stream was cut", { cause: err });
      }
      if (cut instanceof ComputeError && final.has(cut.code)) {
        throw cut;
      }
      // Only quick failures without output count: a stream that ran a while (they end after an hour) resumes freely.
      failures = progressed || Date.now() - began > 60_000 ? 0 : failures + 1;
      if (failures > this.#ctx.transport.maxRetries) {
        throw cut ?? new ComputeConnectionError("the output stream ended before the command did");
      }
      if (failures > 0) {
        await sleep(backoff(failures), signal);
      }
    }
  }
}

/** Up to 1 MiB of one stream's bytes. */
class Kept {
  readonly #parts: Uint8Array[] = [];
  #size = 0;
  capped = false;

  add(data: Uint8Array): void {
    const room = keep - this.#size;
    if (data.length > room) {
      this.capped = true;
      data = data.subarray(0, Math.max(room, 0));
    }
    if (data.length > 0) {
      this.#parts.push(data);
      this.#size += data.length;
    }
  }

  text(): string {
    const all = new Uint8Array(this.#size);
    let at = 0;
    for (const p of this.#parts) {
      all.set(p, at);
      at += p.length;
    }
    return new TextDecoder().decode(all);
  }
}

function request(options: CallOptions) {
  return { timeoutMs: options.requestTimeoutMs, signal: options.signal };
}
