"""Server-sent events, read as the HTML standard reads them, from bytes as they arrive."""

from __future__ import annotations

import codecs
from typing import List, NamedTuple, Optional


class ServerEvent(NamedTuple):
    """One server-sent event."""

    #: Its type ("message" when it names none).
    event: str
    data: str
    #: Its own ID, when it carries one.
    id: Optional[str]


class EventParser:
    """Turns a text/event-stream body's bytes into events. An event not ended by a blank line is never returned."""

    def __init__(self) -> None:
        self._decoder = codecs.getincrementaldecoder("utf-8")(errors="replace")
        self._buf = ""
        self._type = ""
        self._data: List[str] = []
        self._id: Optional[str] = None

    def feed(self, chunk: bytes) -> List[ServerEvent]:
        buf = self._buf + self._decoder.decode(chunk)
        out: List[ServerEvent] = []
        at = 0
        while True:
            cr, lf = buf.find("\r", at), buf.find("\n", at)
            ends = [i for i in (cr, lf) if i >= 0]
            if not ends:
                break
            end = min(ends)
            nxt = end + 1
            if buf[end] == "\r":
                if end + 1 == len(buf):
                    break  # a CR at the end: the LF of a CRLF may follow
                if buf[end + 1] == "\n":
                    nxt = end + 2
            line = buf[at:end]
            at = nxt
            ev = self._line(line)
            if ev is not None:
                out.append(ev)
        self._buf = buf[at:]
        return out

    def _line(self, line: str) -> Optional[ServerEvent]:
        if line == "":
            ev = ServerEvent(self._type or "message", "\n".join(self._data), self._id) if self._data else None
            self._type, self._data, self._id = "", [], None
            return ev
        if line.startswith(":"):
            return None  # a comment: a keep-alive
        field, _, value = line.partition(":")
        if value.startswith(" "):
            value = value[1:]
        if field == "event":
            self._type = value
        elif field == "data":
            self._data.append(value)
        elif field == "id" and "\0" not in value:
            self._id = value
        return None
