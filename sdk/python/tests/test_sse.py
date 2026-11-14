from __future__ import annotations

from typing import List, Sequence, Union

from impulse_compute import EventParser, ServerEvent


def events(chunks: Sequence[Union[str, bytes]]) -> List[ServerEvent]:
    p = EventParser()
    out: List[ServerEvent] = []
    for c in chunks:
        out.extend(p.feed(c.encode() if isinstance(c, str) else c))
    return out


def test_reads_ids_types_data_lines_and_comments() -> None:
    got = events([": hello\n\n", "id: 7\nevent: stdout\ndata: YQ==\n\n", "data: one\ndata: two\n\n", "event: exit\ndata:{}\n\n"])
    assert got == [ServerEvent("stdout", "YQ==", "7"), ServerEvent("message", "one\ntwo", None), ServerEvent("exit", "{}", None)]


def test_reads_lines_split_anywhere_ended_by_lf_crlf_or_cr() -> None:
    text = "id: 1\r\nevent: a\r\ndata: x\r\n\r\nid: 2\revent: b\rdata: y\r\rid: 3\nevent: c\ndata: z\n\n"
    expected = [ServerEvent("a", "x", "1"), ServerEvent("b", "y", "2"), ServerEvent("c", "z", "3")]
    assert events([text]) == expected
    raw = text.encode()
    assert events([raw[i : i + 1] for i in range(len(raw))]) == expected


def test_decodes_text_split_inside_a_character() -> None:
    raw = "data: é\n\n".encode()
    assert events([raw[:7], raw[7:]]) == [ServerEvent("message", "é", None)]


def test_drops_an_event_without_data_and_one_never_ended() -> None:
    assert events(["event: ping\n\n", "id: 1\nevent: stdout\ndata: YQ=="]) == []
