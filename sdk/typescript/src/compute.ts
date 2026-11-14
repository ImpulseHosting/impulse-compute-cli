import type { CallOptions } from "./commands.js";
import type { Context } from "./context.js";
import { OperationFailedError, OperationTimeoutError } from "./errors.js";
import { Api } from "./generated.js";
import type { Environment, Operation, Template } from "./generated.js";
import { Sandboxes } from "./sandbox.js";
import { Transport } from "./transport.js";
import type { ClientOptions } from "./transport.js";
import { sleep } from "./util.js";

/** The ImpulseCompute client. */
export class Compute {
  /** One method per API operation, for what the helpers do not cover. */
  readonly api: Api;
  readonly sandboxes: Sandboxes;
  readonly templates: Templates;
  readonly operations: Operations;

  constructor(options: ClientOptions = {}) {
    const transport = new Transport(options);
    const ctx: Context = { api: new Api(transport), transport };
    this.api = ctx.api;
    this.operations = new Operations(ctx);
    this.sandboxes = new Sandboxes(ctx);
    this.templates = new Templates(ctx, this.operations);
  }

  /** The environment the API key belongs to: its plan, limits and egress addresses. */
  environment(options: CallOptions = {}): Promise<Environment> {
    return this.api.getEnvironment(request(options));
  }
}

export interface WaitOptions {
  /** How long to wait, in milliseconds. Default: 600000. */
  timeoutMs?: number;
  signal?: AbortSignal;
}

/** Operations: the work an asynchronous call started. */
export class Operations {
  readonly #ctx: Context;

  constructor(ctx: Context) {
    this.#ctx = ctx;
  }

  get(id: string, options: CallOptions = {}): Promise<Operation> {
    return this.#ctx.api.getOperation(id, request(options));
  }

  /** Waits for an operation to end: its last state when it succeeded, OperationFailedError when it failed. */
  async wait(operation: Operation | string, options: WaitOptions = {}): Promise<Operation> {
    const timeoutMs = options.timeoutMs ?? 600_000;
    const began = Date.now();
    let op = typeof operation === "string" ? await this.get(operation, { signal: options.signal }) : operation;
    let interval = 500;
    while (!op.terminal) {
      const left = timeoutMs - (Date.now() - began);
      if (left <= 0) {
        throw new OperationTimeoutError(op, timeoutMs);
      }
      await sleep(Math.min(interval, left), options.signal);
      interval = Math.min(interval * 1.5, 5000);
      op = await this.get(op.id, { signal: options.signal });
    }
    if (op.state === "failed") {
      throw new OperationFailedError(op);
    }
    return op;
  }
}

export interface TemplateBuildOptions extends CallOptions {
  /** The template's name. */
  name: string;
  /** An upload's ID: a packed source tree, built with its Dockerfile. */
  upload?: string;
  /** The Dockerfile's path in the upload. Default: Dockerfile. */
  dockerfilePath?: string;
  /** The directory within the upload to build from. Default: its top. */
  root?: string;
  /** An OCI image (linux/amd64) to build from instead: `name:tag` or `name@sha256:…`. */
  image?: string;
  /** One of the environment's secrets holding `username:password` to pull the image with. */
  registrySecret?: string;
  /** The user a sandbox's commands and files act as by default. Default: root. */
  user?: string;
  description?: string;
  /** How long to wait for the build, in milliseconds. Default: 1800000. */
  timeoutMs?: number;
  idempotencyKey?: string;
}

/** Templates: what sandboxes are made from. */
export class Templates {
  readonly #ctx: Context;
  readonly #operations: Operations;

  constructor(ctx: Context, operations: Operations) {
    this.#ctx = ctx;
    this.#operations = operations;
  }

  /** The built-in templates and yours. */
  async list(options: CallOptions = {}): Promise<Template[]> {
    return (await this.#ctx.api.listTemplates(request(options))).items;
  }

  get(ref: string, options: CallOptions = {}): Promise<Template> {
    return this.#ctx.api.getTemplate(ref, request(options));
  }

  delete(ref: string, options: CallOptions = {}): Promise<void> {
    return this.#ctx.api.deleteTemplate(ref, request(options));
  }

  /**
   * Builds a template from an upload or an image, and waits for it: OperationFailedError when the build fails. A name
   * the environment has rebuilds that template, which serves creates as it was until the new one is built.
   */
  async build(options: TemplateBuildOptions): Promise<Template> {
    if ((options.upload === undefined) === (options.image === undefined)) {
      throw new TypeError("a template is built from an upload or an image: one of them");
    }
    const source =
      options.upload !== undefined
        ? { upload: options.upload, dockerfile_path: options.dockerfilePath, root: options.root }
        : { image: options.image as string, registry_secret: options.registrySecret };
    const op = await this.#ctx.api.createTemplate(
      { name: options.name, source, user: options.user, description: options.description },
      { ...request(options), idempotencyKey: options.idempotencyKey },
    );
    await this.#operations.wait(op, { timeoutMs: options.timeoutMs ?? 1_800_000, signal: options.signal });
    return this.get(options.name, options);
  }
}

function request(options: CallOptions) {
  return { timeoutMs: options.requestTimeoutMs, signal: options.signal };
}
