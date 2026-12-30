"""The errors the SDK raises."""

from __future__ import annotations

from typing import TYPE_CHECKING, Any, Dict, List, Mapping, Optional

if TYPE_CHECKING:
    from ._models import CommandResult


class ImpulseComputeError(Exception):
    """Every error the SDK raises."""


class ComputeError(ImpulseComputeError):
    """The API answered with an error: a problem, or (``unexpected_response``) an answer that was not one."""

    def __init__(
        self,
        *,
        status: int,
        code: str,
        title: str,
        detail: Optional[str] = None,
        request_id: Optional[str] = None,
        retryable: bool = False,
        retry_after: Optional[float] = None,
        invalid_params: Optional[List[Dict[str, Any]]] = None,
        resource_id: Optional[str] = None,
        operation_id: Optional[str] = None,
        limit: Optional[Mapping[str, Any]] = None,
        problem: Optional[Mapping[str, Any]] = None,
        attempts: int = 1,
    ) -> None:
        where = ", ".join(x for x in (str(status), f"request {request_id}" if request_id else "") if x)
        super().__init__(f"{code}: {detail or title} ({where})")
        #: The HTTP status.
        self.status = status
        #: What went wrong, from the API's registry of problem codes.
        self.code = code
        self.title = title
        self.detail = detail
        #: The request's ID: quote it to support.
        self.request_id = request_id
        #: Whether the same request may succeed later.
        self.retryable = retryable
        #: Seconds to wait before trying again, when the API says.
        self.retry_after = retry_after
        #: The parameters at fault (``invalid_params``), each with its reason.
        self.invalid_params: List[Dict[str, Any]] = list(invalid_params or [])
        self.resource_id = resource_id
        self.operation_id = operation_id
        #: The limit reached (``quota_exceeded``, ``rate_limited``).
        self.limit = dict(limit) if limit is not None else None
        #: The problem as the API sent it.
        self.problem = dict(problem) if problem is not None else None
        #: How many attempts the call made: more than one when it was retried.
        self.attempts = attempts

    @classmethod
    def from_problem(cls, problem: Mapping[str, Any], status: int, request_id: Optional[str], attempts: int) -> ComputeError:
        retry_after = problem.get("retry_after")
        return cls(
            status=status,
            code=str(problem.get("code")),
            title=str(problem.get("title", "")),
            detail=problem.get("detail"),
            request_id=problem.get("request_id") or request_id,
            retryable=bool(problem.get("retryable", False)),
            retry_after=float(retry_after) if isinstance(retry_after, (int, float)) else None,
            invalid_params=problem.get("invalid_params"),
            resource_id=problem.get("resource_id"),
            operation_id=problem.get("operation_id"),
            limit=problem.get("limit"),
            problem=problem,
            attempts=attempts,
        )

    def path_reason(self) -> Optional[str]:
        """The reason the sandbox gave for refusing a path (``not_found``, ``permission_denied``, ...), if it did."""
        if self.code != "invalid_params":
            return None
        for p in self.invalid_params:
            if p.get("name") in ("path", "from", "to"):
                code = p.get("code")
                return str(code) if code is not None else None
        return None


class ComputeConnectionError(ImpulseComputeError):
    """The API could not be reached, or did not answer in time, after the call's retries."""

    def __init__(self, message: str, *, request_id: Optional[str] = None, attempts: int = 1, timed_out: bool = False) -> None:
        super().__init__(message)
        self.request_id = request_id
        self.attempts = attempts
        #: The last attempt timed out.
        self.timed_out = timed_out


class DisconnectedError(ImpulseComputeError):
    """A read of a command's output stopped: its handle was disconnected (the command runs on)."""

    def __init__(self) -> None:
        super().__init__("the handle was disconnected from the command's output")


class OperationFailedError(ImpulseComputeError):
    """An operation ended in failure."""

    def __init__(self, operation: Mapping[str, Any]) -> None:
        reason = operation.get("reason_code")
        super().__init__(f"operation {operation.get('id')} ({operation.get('kind')}) failed" + (f": {reason}" if reason else ""))
        self.operation = dict(operation)
        #: Why, from the API's registry (for example ``build_failed``).
        self.reason_code: Optional[str] = reason


class OperationTimeoutError(ImpulseComputeError):
    """An operation was still under way when the wait for it ran out."""

    def __init__(self, operation: Mapping[str, Any], waited: float) -> None:
        super().__init__(f"operation {operation.get('id')} ({operation.get('kind')}) was still {operation.get('state')} after {round(waited)} s")
        #: The operation as last seen.
        self.operation = dict(operation)


class CommandExitError(ImpulseComputeError):
    """A command asked to be checked did not exit 0."""

    def __init__(self, result: CommandResult) -> None:
        if result.state == "exited":
            how = f"exited {result.exit_code}"
        elif result.signal:
            how = f"{result.state.replace('_', ' ')} ({result.signal})"
        else:
            how = result.state.replace("_", " ")
        err = result.stderr.rstrip()
        if len(err) > 500:
            err = "…" + err[-500:]
        super().__init__(f"the command {how}" + (f": {err}" if err else ""))
        self.result = result

    @property
    def exit_code(self) -> Optional[int]:
        return self.result.exit_code


def status_of(code: str) -> int:
    """The status a problem of code would answer with (an event stream's error carries no status of its own)."""
    return {
        "invalid_request": 400,
        "unauthenticated": 401,
        "permission_denied": 403,
        "source_denied": 403,
        "resource_not_found": 404,
        "lifecycle_conflict": 409,
        "environment_suspended": 409,
        "name_conflict": 409,
        "idempotency_conflict": 409,
        "secret_already_issued": 409,
        "invalid_params": 422,
        "quota_exceeded": 429,
        "rate_limited": 429,
        "service_unavailable": 503,
    }.get(code, 500)


class PlatformError(ImpulseComputeError):
    """The Platform API answered with an error (or ``unexpected_response`` when the answer was not valid JSON)."""

    def __init__(
        self,
        *,
        status: int,
        code: str,
        title: str,
        detail: Optional[str] = None,
        request_id: Optional[str] = None,
        retryable: bool = False,
        retry_after: Optional[float] = None,
        problem: Optional[Mapping[str, Any]] = None,
        attempts: int = 1,
    ) -> None:
        where = ", ".join(x for x in (str(status), f"request {request_id}" if request_id else "") if x)
        super().__init__(f"{code}: {detail or title} ({where})")
        self.status = status
        self.code = code
        self.title = title
        self.detail = detail
        self.request_id = request_id
        self.retryable = retryable
        self.retry_after = retry_after
        self.problem = dict(problem) if problem is not None else None
        self.attempts = attempts


class PlatformConnectionError(ImpulseComputeError):
    """The Platform API could not be reached, or did not answer in time, after the call's retries."""

    def __init__(
        self,
        message: str,
        *,
        request_id: Optional[str] = None,
        attempts: int = 1,
        timed_out: bool = False,
    ) -> None:
        super().__init__(message)
        self.request_id = request_id
        self.attempts = attempts
        self.timed_out = timed_out
