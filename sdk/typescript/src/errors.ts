import type { ExecSession, Operation, Problem, ProblemInvalidParamsItem, ProblemLimit } from "./generated.js";

/** Every error the SDK throws. */
export class ImpulseComputeError extends Error {
  constructor(message: string, options?: { cause?: unknown }) {
    super(message, options);
    this.name = new.target.name;
  }
}

/** What went wrong, from the API's registry of problem codes. */
export type ProblemCode = Problem["code"];

/** The API answered with an error: a problem, or (`unexpected_response`) an answer that was not one. */
export class ComputeError extends ImpulseComputeError {
  /** The HTTP status. */
  readonly status: number;
  readonly code: ProblemCode | "unexpected_response";
  readonly title: string;
  readonly detail: string | undefined;
  /** The request's ID: quote it to support. */
  readonly requestId: string | undefined;
  /** Whether the same request may succeed later. */
  readonly retryable: boolean;
  /** Seconds to wait before trying again, when the API says. */
  readonly retryAfter: number | undefined;
  /** The parameters at fault (`invalid_params`), each with its reason. */
  readonly invalidParams: ProblemInvalidParamsItem[];
  readonly resourceId: string | undefined;
  readonly operationId: string | undefined;
  /** The limit reached (`quota_exceeded`, `rate_limited`). */
  readonly limit: ProblemLimit | undefined;
  /** The problem as the API sent it. */
  readonly problem: Problem | undefined;
  /** How many attempts the call made: more than one when it was retried. */
  readonly attempts: number;

  constructor(init: {
    status: number;
    code: ProblemCode | "unexpected_response";
    title: string;
    detail?: string | undefined;
    requestId?: string | undefined;
    retryable?: boolean | undefined;
    retryAfter?: number | undefined;
    invalidParams?: ProblemInvalidParamsItem[] | undefined;
    resourceId?: string | undefined;
    operationId?: string | undefined;
    limit?: ProblemLimit | undefined;
    problem?: Problem | undefined;
    attempts?: number | undefined;
  }) {
    const where = [String(init.status), init.requestId ? `request ${init.requestId}` : ""].filter(Boolean).join(", ");
    super(`${init.code}: ${init.detail || init.title} (${where})`);
    this.status = init.status;
    this.code = init.code;
    this.title = init.title;
    this.detail = init.detail;
    this.requestId = init.requestId;
    this.retryable = init.retryable ?? false;
    this.retryAfter = init.retryAfter;
    this.invalidParams = init.invalidParams ?? [];
    this.resourceId = init.resourceId;
    this.operationId = init.operationId;
    this.limit = init.limit;
    this.problem = init.problem;
    this.attempts = init.attempts ?? 1;
  }

  /** An error from a problem the API answered. */
  static fromProblem(problem: Problem, status: number, requestId: string | undefined, attempts: number): ComputeError {
    return new ComputeError({
      status,
      code: problem.code,
      title: problem.title,
      detail: problem.detail,
      requestId: problem.request_id ?? requestId,
      retryable: problem.retryable,
      retryAfter: problem.retry_after ?? undefined,
      invalidParams: problem.invalid_params,
      resourceId: problem.resource_id ?? undefined,
      operationId: problem.operation_id ?? undefined,
      limit: problem.limit ?? undefined,
      problem,
      attempts,
    });
  }

  /** The reason the sandbox gave for refusing a path (`not_found`, `permission_denied`, ...), if it did. */
  pathReason(): string | undefined {
    if (this.code !== "invalid_params") {
      return undefined;
    }
    return this.invalidParams.find((p) => p.name === "path" || p.name === "from" || p.name === "to")?.code;
  }
}

/** The API could not be reached, or did not answer in time, after the call's retries. */
export class ComputeConnectionError extends ImpulseComputeError {
  readonly requestId: string | undefined;
  readonly attempts: number;
  /** The last attempt timed out. */
  readonly timedOut: boolean;

  constructor(message: string, init: { cause?: unknown; requestId?: string; attempts?: number; timedOut?: boolean } = {}) {
    super(message, { cause: init.cause });
    this.requestId = init.requestId;
    this.attempts = init.attempts ?? 1;
    this.timedOut = init.timedOut ?? false;
  }
}

/** A read of a command's output stopped: its handle was disconnected (the command runs on). */
export class DisconnectedError extends ImpulseComputeError {
  constructor() {
    super("the handle was disconnected from the command's output");
  }
}

/** An operation ended in failure. */
export class OperationFailedError extends ImpulseComputeError {
  readonly operation: Operation;
  /** Why, from the API's registry (for example `build_failed`). */
  readonly reasonCode: string | undefined;

  constructor(operation: Operation) {
    super(`operation ${operation.id} (${operation.kind}) failed${operation.reason_code ? `: ${operation.reason_code}` : ""}`);
    this.operation = operation;
    this.reasonCode = operation.reason_code ?? undefined;
  }
}

/** An operation was still under way when the wait for it ran out. */
export class OperationTimeoutError extends ImpulseComputeError {
  /** The operation as last seen. */
  readonly operation: Operation;

  constructor(operation: Operation, waitedMs: number) {
    super(`operation ${operation.id} (${operation.kind}) was still ${operation.state} after ${Math.round(waitedMs / 1000)} s`);
    this.operation = operation;
  }
}

/** A command asked to be checked did not exit 0. */
export class CommandExitError extends ImpulseComputeError {
  readonly result: CommandOutcome;

  constructor(result: CommandOutcome) {
    const how =
      result.state === "exited"
        ? `exited ${result.exitCode}`
        : result.signal
          ? `${result.state.replace("_", " ")} (${result.signal})`
          : result.state.replace("_", " ");
    super(`the command ${how}${result.stderr ? `: ${tail(result.stderr)}` : ""}`);
    this.result = result;
  }

  get exitCode(): number | null {
    return this.result.exitCode;
  }
}

/** A finished command, as CommandExitError holds it (CommandResult in the commands module). */
export interface CommandOutcome {
  exitCode: number | null;
  stdout: string;
  stderr: string;
  state: ExecSession["state"];
  signal: string | null;
  truncated: boolean;
  exec: ExecSession;
}

function tail(text: string): string {
  const t = text.trimEnd();
  return t.length > 500 ? `…${t.slice(-500)}` : t;
}

/** The status a problem of code would answer with (an event stream's error carries no status of its own). */
export function statusOf(code: string): number {
  switch (code) {
    case "invalid_request":
      return 400;
    case "unauthenticated":
      return 401;
    case "permission_denied":
    case "source_denied":
      return 403;
    case "resource_not_found":
      return 404;
    case "lifecycle_conflict":
    case "environment_suspended":
    case "name_conflict":
    case "idempotency_conflict":
    case "secret_already_issued":
      return 409;
    case "invalid_params":
      return 422;
    case "quota_exceeded":
    case "rate_limited":
      return 429;
    case "service_unavailable":
      return 503;
  }
  return 500;
}

/** A Platform API error payload: either Platform's `{ error, code? }` shape or an RFC 7807 problem object. */
export interface PlatformProblem {
  error?: string;
  code?: string;
  message?: string;
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  request_id?: string;
  retryable?: boolean;
  retry_after?: number | null;
  [key: string]: unknown;
}

/** The Platform API answered with an error (or `unexpected_response` when the answer was not valid JSON). */
export class PlatformError extends ImpulseComputeError {
  readonly status: number;
  readonly code: string;
  readonly title: string;
  readonly detail: string | undefined;
  readonly requestId: string | undefined;
  readonly retryable: boolean;
  readonly retryAfter: number | undefined;
  readonly problem: PlatformProblem | undefined;
  readonly attempts: number;

  constructor(init: {
    status: number;
    code: string;
    title: string;
    detail?: string | undefined;
    requestId?: string | undefined;
    retryable?: boolean | undefined;
    retryAfter?: number | undefined;
    problem?: PlatformProblem | undefined;
    attempts?: number | undefined;
  }) {
    const where = [String(init.status), init.requestId ? `request ${init.requestId}` : ""].filter(Boolean).join(", ");
    super(`${init.code}: ${init.detail || init.title} (${where})`);
    this.status = init.status;
    this.code = init.code;
    this.title = init.title;
    this.detail = init.detail;
    this.requestId = init.requestId;
    this.retryable = init.retryable ?? false;
    this.retryAfter = init.retryAfter;
    this.problem = init.problem;
    this.attempts = init.attempts ?? 1;
  }
}

/** The Platform API could not be reached, or did not answer in time, after the call's retries. */
export class PlatformConnectionError extends ImpulseComputeError {
  readonly requestId: string | undefined;
  readonly attempts: number;
  readonly timedOut: boolean;

  constructor(message: string, init: { cause?: unknown; requestId?: string; attempts?: number; timedOut?: boolean } = {}) {
    super(message, { cause: init.cause });
    this.requestId = init.requestId;
    this.attempts = init.attempts ?? 1;
    this.timedOut = init.timedOut ?? false;
  }
}
