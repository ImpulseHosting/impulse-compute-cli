"""What the helpers return, alike for the sync and the async client."""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime
from typing import Dict, List, Literal, Optional

from ._generated import ExecSession

#: The header that carries a private port's access token.
PREVIEW_TOKEN_HEADER = "Impulse-Preview-Token"


@dataclass(frozen=True)
class CommandResult:
    """A finished command."""

    #: Its exit status: None when a signal ended it, or it had not ended.
    exit_code: Optional[int]
    #: Its standard output, as UTF-8 text (up to 1 MiB; a terminal's output is here too).
    stdout: str
    #: Its standard error (up to 1 MiB).
    stderr: str
    #: How it ended: ``exited``, ``timed_out``, ``killed``, ``failed`` or ``lost``.
    state: str
    #: The signal that ended it (KILL for a timeout).
    signal: Optional[str]
    #: Output was missed, or there was more than was kept.
    truncated: bool
    #: The command as the API last showed it.
    exec: ExecSession = field(repr=False)


@dataclass(frozen=True)
class CommandEvent:
    """What a command's output stream carries: ``stdout`` or ``stderr`` bytes, a ``gap`` of output missed, its ``exit``."""

    type: Literal["stdout", "stderr", "gap", "exit"]
    #: A record's bytes.
    data: bytes = b""
    #: A record's sequence number.
    seq: int = 0
    #: A gap's: the records either side of those missed.
    after_seq: int = 0
    next_seq: int = 0
    #: The exit's: the command as it ended.
    exec: Optional[ExecSession] = field(default=None, repr=False)


@dataclass(frozen=True)
class FileInfo:
    """A file, directory or link in a sandbox."""

    name: str
    #: Its absolute path.
    path: str
    type: Literal["file", "dir", "symlink", "other"]
    size: int
    #: Its permission bits (for example 0o644).
    mode: int
    uid: int
    gid: int
    owner: str
    group: str
    modified_at: datetime
    #: Where a symlink points.
    symlink_target: Optional[str]


@dataclass(frozen=True)
class Listing:
    """A directory's entries, sorted by name."""

    #: The directory's absolute path.
    path: str
    entries: List[FileInfo]
    #: Entries left out: names that are not UTF-8.
    unlisted: int
    #: The directory has more entries than are listed (over 100,000).
    partial: bool


@dataclass(frozen=True)
class Preview:
    """A sandbox port exposed through the gateway."""

    port: int
    #: Its address (https).
    url: str
    #: Anyone with the URL may open it; otherwise a request needs the access token.
    public: bool
    created_at: datetime
    #: The access token: only in the answer that minted it (an expose that made the port private, or a rotation).
    access_token: Optional[str] = field(default=None, repr=False)
    token_expires_at: Optional[datetime] = None

    def headers(self) -> Dict[str, str]:
        """Headers that let a request through: the access token, when there is one."""
        return {PREVIEW_TOKEN_HEADER: self.access_token} if self.access_token else {}
