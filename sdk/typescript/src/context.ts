import type { Api } from "./generated.js";
import type { Transport } from "./transport.js";

/** What the helpers share: the generated client, and the transport's settings. */
export interface Context {
  api: Api;
  transport: Transport;
}
