"""Reduce ordered synthetic notifications for a fully collected session."""

from dataclasses import dataclass


@dataclass(frozen=True)
class Observation:
    exit_status: int
    stopped: bool
    failed: tuple[str, ...]
    skipped: tuple[str, ...]
    unfinished: tuple[str, ...]
    never_started: tuple[str, ...]

    @property
    def complete(self):
        return not (self.stopped or self.unfinished or self.never_started)


def observe(collected, notifications, exit_status):
    """Use collection positions as aliases. Stop freezes the observed frontier."""
    states = {}
    for item in collected:
        if item in states:
            raise ValueError("duplicate collected item")
        states[item] = "pending"

    stopped = False
    for event in notifications:
        if event == ("stop",):
            stopped = True
            break
        if len(event) == 2 and event[0] == "start":
            _, item = event
            expected, outcome = "pending", "started"
        elif len(event) == 3 and event[0] == "terminal":
            _, item, outcome = event
            if outcome not in ("passed", "failed", "skipped"):
                raise ValueError("unknown outcome")
            expected = "started"
        else:
            raise ValueError("unknown notification")
        if states.get(item) != expected:
            raise ValueError("invalid item transition")
        states[item] = outcome

    def aliases(state):
        return tuple(
            f"t{i}" for i, value in enumerate(states.values(), 1) if value == state
        )

    return Observation(
        exit_status=exit_status,
        stopped=stopped,
        failed=aliases("failed"),
        skipped=aliases("skipped"),
        unfinished=aliases("started"),
        never_started=aliases("pending"),
    )
