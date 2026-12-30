import { Commands } from "./commands.js";
import type { CallOptions } from "./commands.js";
import type { Context } from "./context.js";
import { Files } from "./files.js";
import type { SandboxActAs, SandboxGrant, Sandbox as SandboxInfo } from "./generated.js";
import { Ports } from "./ports.js";
import { duration, time } from "./util.js";

export interface SandboxCreateOptions extends CallOptions {
  /** A built-in template (base, node or deno) or one of yours. Default: base. */
  template?: string;
  /** Its name, unique in the environment: lowercase letters, digits and hyphens. */
  name?: string;
  /** How long it lives: "30m", or milliseconds. */
  ttl?: string | number;
  /** How long it may sit idle before it is suspended ("10m" by default); null never suspends it. */
  idleSuspend?: string | number | null;
  vcpu?: number;
  memoryMb?: number;
  /** Environment variables for its commands. */
  env?: Record<string, string>;
  /** Names of the environment's secrets to give it. */
  secrets?: string[];
  /**
   * The firewall policy its traffic out follows: one of the environment's, or open, none or allowlist. Default:
   * allowlist, which is empty: a sandbox made without a policy reaches no network at all.
   */
  firewallPolicy?: string;
  labels?: Record<string, string>;
  /**
   * A scoped sandbox's grant: a prefix of one of the environment's per-workload storage bindings, read-only unless
   * access is "read_write". The sandbox holds no standing key: its host serves it keys of that scope alone, an hour
   * each, which the AWS SDKs fetch and refresh themselves; its firewall policy reaches the binding's Objects server by
   * name. Needs a key with compute:manage as well as compute:sandbox.
   */
  grant?: SandboxGrantOptions;
  /**
   * Act as one of an Impulse Auth service's users: the environment's auth binding of the service and the access token
   * it issued the user (the user's own, ending at least a minute from now, within the hour and no later than the
   * sandbox). Its host serves the token at IMPULSE_ACT_AS_TOKEN_URI to a request carrying
   * IMPULSE_ACT_AS_AUTHORIZATION. The token is the user's whole credential: anything in the sandbox can read it.
   */
  actAs?: SandboxActAsOptions;
  /** Makes the create happen once, however often it is sent with this key. */
  idempotencyKey?: string;
}

/** A scoped sandbox's grant of a prefix of a per-workload storage binding's bucket. */
export interface SandboxGrantOptions {
  /** The per-workload storage binding, by its name. */
  binding: string;
  /** The prefix of its bucket the sandbox's keys reach, such as "runs/1/" (the sandbox's S3_PREFIX). */
  prefix: string;
  /** "read_only" (the default): the keys read and list the prefix; "read_write": they also write and delete there. */
  access?: "read_only" | "read_write";
}

/** Acting as one of an Impulse Auth service's users. */
export interface SandboxActAsOptions {
  /** The environment's auth binding of the service. */
  authBinding: string;
  /** The access token the service issued the user. */
  userAccessToken: string;
}

export interface ReplaceActAsOptions extends CallOptions {
  /** The auth binding the sandbox acts through. Default: the one it was made with. */
  authBinding?: string;
  /** Makes the replacement happen once, however often it is sent with this key. */
  idempotencyKey?: string;
}

/** A sandbox: a microVM of its own, with commands, files and ports. */
export class Sandbox {
  /** The sandbox as the API last showed it. */
  info: SandboxInfo;
  readonly commands: Commands;
  readonly files: Files;
  readonly ports: Ports;
  readonly #ctx: Context;

  constructor(ctx: Context, info: SandboxInfo) {
    this.#ctx = ctx;
    this.info = info;
    this.commands = new Commands(ctx, info.id);
    this.files = new Files(ctx, info.id);
    this.ports = new Ports(ctx, info.id);
  }

  get id(): string {
    return this.info.id;
  }

  get name(): string {
    return this.info.name;
  }

  get template(): string {
    return this.info.template;
  }

  get state(): SandboxInfo["state"] {
    return this.info.state;
  }

  get labels(): Record<string, string> {
    return this.info.labels ?? {};
  }

  get expiresAt(): Date | undefined {
    return time(this.info.expires_at);
  }

  get createdAt(): Date {
    return time(this.info.created_at);
  }

  /** Its grant as its VM booted with it (undefined for a sandbox made without one). */
  get grant(): SandboxGrant | undefined {
    return this.info.bindings?.[0];
  }

  /** What it acts as, never the token (null for a sandbox made without act_as). */
  get actAs(): SandboxActAs | null {
    return this.info.act_as ?? null;
  }

  /**
   * Gives a sandbox made with act_as another access token for the same user, checked as at its create; its host
   * serves it in place of the one before within seconds (a copy of that one a process made stays valid until it ends).
   */
  async replaceActAs(userAccessToken: string, options: ReplaceActAsOptions = {}): Promise<this> {
    const authBinding = options.authBinding ?? this.info.act_as?.auth_binding;
    if (!authBinding) {
      throw new TypeError("this sandbox was made without act_as: what a sandbox acts as is fixed when it is made");
    }
    this.info = await this.#ctx.api.replaceSandboxActAs(
      this.id,
      { auth_binding: authBinding, user_access_token: userAccessToken },
      { ...request(options), idempotencyKey: options.idempotencyKey },
    );
    return this;
  }

  /** Stops serving its act_as token; replaceActAs can give it one again. A copy a process made stays valid until it ends. */
  async dropActAs(options: CallOptions & { idempotencyKey?: string } = {}): Promise<this> {
    this.info = await this.#ctx.api.dropSandboxActAs(this.id, { ...request(options), idempotencyKey: options.idempotencyKey });
    return this;
  }

  /** Reads the sandbox's state again. */
  async refresh(options: CallOptions = {}): Promise<this> {
    this.info = await this.#ctx.api.getSandbox(this.id, request(options));
    return this;
  }

  /** Suspends it: its memory and disk are saved and its memory released, kept until it expires. */
  async suspend(options: CallOptions = {}): Promise<this> {
    this.info = await this.#ctx.api.suspendSandbox(this.id, request(options));
    return this;
  }

  /** Resumes it as it was. */
  async resume(options: CallOptions = {}): Promise<this> {
    this.info = await this.#ctx.api.resumeSandbox(this.id, request(options));
    return this;
  }

  /** Makes it expire ttl from now ("1h", or milliseconds), within its plan's longest life from its creation. */
  async extend(ttl: string | number, options: CallOptions = {}): Promise<this> {
    this.info = await this.#ctx.api.extendSandbox(this.id, { ttl: duration(ttl) as string }, request(options));
    return this;
  }

  /** Destroys it, and everything in it. */
  async destroy(options: CallOptions = {}): Promise<void> {
    await this.#ctx.api.destroySandbox(this.id, request(options));
  }
}

/** An environment's sandboxes. */
export class Sandboxes {
  readonly #ctx: Context;

  constructor(ctx: Context) {
    this.#ctx = ctx;
  }

  /** Creates a sandbox from a template (restored from its snapshot, not booted): ready when this returns. */
  async create(options: SandboxCreateOptions = {}): Promise<Sandbox> {
    const info = await this.#ctx.api.createSandbox(
      {
        template: options.template,
        name: options.name,
        ttl: duration(options.ttl),
        idle_suspend: options.idleSuspend === null ? null : duration(options.idleSuspend),
        vcpu: options.vcpu,
        memory_mb: options.memoryMb,
        env: options.env,
        secrets: options.secrets,
        firewall_policy: options.firewallPolicy,
        labels: options.labels,
        bindings: options.grant && [{ binding: options.grant.binding, prefix: options.grant.prefix, access: options.grant.access }],
        act_as: options.actAs && { auth_binding: options.actAs.authBinding, user_access_token: options.actAs.userAccessToken },
      },
      { ...request(options), idempotencyKey: options.idempotencyKey },
    );
    return new Sandbox(this.#ctx, info);
  }

  /** A sandbox, by its ID or name. */
  async get(ref: string, options: CallOptions = {}): Promise<Sandbox> {
    return new Sandbox(this.#ctx, await this.#ctx.api.getSandbox(ref, request(options)));
  }

  /** Every sandbox (with label, those labelled `key=value`), page by page as they are read. */
  async *list(options: { label?: string; pageSize?: number } & CallOptions = {}): AsyncGenerator<Sandbox> {
    let cursor: string | undefined;
    do {
      const page = await this.#ctx.api.listSandboxes({ cursor, limit: options.pageSize, label: options.label }, request(options));
      for (const info of page.items) {
        yield new Sandbox(this.#ctx, info);
      }
      cursor = page.next_cursor ?? undefined;
    } while (cursor);
  }
}

function request(options: CallOptions) {
  return { timeoutMs: options.requestTimeoutMs, signal: options.signal };
}
