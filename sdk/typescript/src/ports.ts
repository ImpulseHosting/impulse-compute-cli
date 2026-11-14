import type { CallOptions } from "./commands.js";
import type { Context } from "./context.js";
import { ComputeError } from "./errors.js";
import type { ExposedPort } from "./generated.js";
import { duration, time } from "./util.js";

/** The header that carries a private port's access token. */
export const PREVIEW_TOKEN_HEADER = "Impulse-Preview-Token";

/** A sandbox port exposed through the gateway. */
export class Preview {
  readonly port: number;
  /** Its address (https). */
  readonly url: string;
  /** Anyone with the URL may open it; otherwise a request needs the access token. */
  readonly public: boolean;
  /** The access token: only in the answer that minted it (an expose that made the port private, or a rotation). */
  readonly accessToken: string | undefined;
  readonly tokenExpiresAt: Date | undefined;
  readonly createdAt: Date;

  constructor(p: ExposedPort) {
    this.port = p.port;
    this.url = p.url;
    this.public = p.public;
    this.accessToken = p.access_token;
    this.tokenExpiresAt = time(p.token_expires_at);
    this.createdAt = time(p.created_at);
  }

  /** Headers that let a request through: the access token, when there is one. */
  headers(): Record<string, string> {
    return this.accessToken ? { [PREVIEW_TOKEN_HEADER]: this.accessToken } : {};
  }
}

export interface ExposeOptions extends CallOptions {
  /** Open to anyone with the URL, for a browser or an iframe. Default: false (token-gated). */
  public?: boolean;
  /** When the token this call mints expires, from now: "30m", or milliseconds. */
  tokenTtl?: string | number;
}

/** The ports one sandbox exposes. */
export class Ports {
  readonly #ctx: Context;
  readonly #sandbox: string;

  constructor(ctx: Context, sandbox: string) {
    this.#ctx = ctx;
    this.#sandbox = sandbox;
  }

  /**
   * Exposes a port, or changes whether an exposed one is public. A port made private gets a new access token, in
   * this answer only; one asked for as it already is stays as it is, its token kept.
   */
  async expose(port: number, options: ExposeOptions = {}): Promise<Preview> {
    try {
      const p = await this.#ctx.api.exposePort(
        this.#sandbox,
        { port, public: options.public, token_ttl: duration(options.tokenTtl) },
        request(options),
      );
      return new Preview(p);
    } catch (err) {
      if (!lost(err)) {
        throw err;
      }
      // An attempt minted the token and its answer was lost: a new one takes its place.
      return this.rotateToken(port, options);
    }
  }

  /** The ports exposed (their tokens are never shown again). */
  async list(options: CallOptions = {}): Promise<Preview[]> {
    const r = await this.#ctx.api.listPorts(this.#sandbox, request(options));
    return r.items.map((p) => new Preview(p));
  }

  /** Stops exposing a port; its token dies with it. */
  async unexpose(port: number, options: CallOptions = {}): Promise<void> {
    await this.#ctx.api.unexposePort(this.#sandbox, port, request(options));
  }

  /**
   * Gives a private port a new access token in place of its old one. The gateways switch within moments: a 401 for
   * the new token just after is worth retrying for a second or two.
   */
  async rotateToken(port: number, options: { tokenTtl?: string | number } & CallOptions = {}): Promise<Preview> {
    for (let tries = 1; ; tries++) {
      try {
        const p = await this.#ctx.api.rotatePortToken(this.#sandbox, port, { token_ttl: duration(options.tokenTtl) }, request(options));
        return new Preview(p);
      } catch (err) {
        if (!lost(err) || tries >= 3) {
          throw err;
        }
      }
    }
  }
}

/** A retry of the SDK's own was told its first attempt minted the token: the answer carrying it was lost. */
function lost(err: unknown): boolean {
  return err instanceof ComputeError && err.code === "secret_already_issued" && err.attempts > 1;
}

function request(options: CallOptions) {
  return { timeoutMs: options.requestTimeoutMs, signal: options.signal };
}
