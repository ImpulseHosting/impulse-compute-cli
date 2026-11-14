import { readWithin } from "./util.js";

/** One server-sent event. */
export interface ServerEvent {
  /** Its type ("message" when it names none). */
  event: string;
  data: string;
  /** Its own ID, when it carries one. */
  id: string | undefined;
}

/**
 * The events of a text/event-stream body, as the HTML standard reads them. A stream that sends nothing, not even a
 * comment, for idleMs is given up (IdleError). Leaving the loop early cancels the body.
 */
export async function* readEvents(body: ReadableStream<Uint8Array>, idleMs: number): AsyncGenerator<ServerEvent> {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let buf = "";
  let type = "";
  let data: string[] = [];
  let id: string | undefined;
  try {
    for (;;) {
      const { done, value } = await readWithin(reader, idleMs);
      if (done) {
        return; // an event not ended by a blank line is dropped
      }
      buf += decoder.decode(value, { stream: true });
      let at = 0;
      for (;;) {
        let end = -1;
        for (let i = at; i < buf.length; i++) {
          const c = buf.charCodeAt(i);
          if (c === 10 || c === 13) {
            end = i;
            break;
          }
        }
        if (end < 0) {
          break;
        }
        let next = end + 1;
        if (buf.charCodeAt(end) === 13) {
          if (end + 1 === buf.length) {
            break; // a CR at the end: the LF of a CRLF may follow
          }
          if (buf.charCodeAt(end + 1) === 10) {
            next = end + 2;
          }
        }
        const line = buf.slice(at, end);
        at = next;
        if (line === "") {
          if (data.length > 0) {
            yield { event: type || "message", data: data.join("\n"), id };
          }
          type = "";
          data = [];
          id = undefined;
          continue;
        }
        if (line.startsWith(":")) {
          continue; // a comment: a keep-alive
        }
        const colon = line.indexOf(":");
        const field = colon < 0 ? line : line.slice(0, colon);
        let v = colon < 0 ? "" : line.slice(colon + 1);
        if (v.startsWith(" ")) {
          v = v.slice(1);
        }
        switch (field) {
          case "event":
            type = v;
            break;
          case "data":
            data.push(v);
            break;
          case "id":
            if (!v.includes("\0")) {
              id = v;
            }
            break;
        }
      }
      buf = buf.slice(at);
    }
  } finally {
    await reader.cancel().catch(() => undefined);
  }
}
