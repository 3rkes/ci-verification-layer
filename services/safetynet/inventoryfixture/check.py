"""Offline observation comparison for one synthetic nightly run."""

# Independent inventory and completion record supplied by the fixture owner.
SCOPE = ("fixture-repo", "nightly-7", "revision-a")
EXPECTED = frozenset({("alpha", 1), ("alpha", 2), ("beta", 1)})
TERMINAL = (SCOPE, "completed")


def complete(snapshot, terminal):
    if snapshot["scope"] != SCOPE or terminal != (SCOPE, "completed"):
        return False
    seen = set()
    for test, attempt, outcome in snapshot["rows"]:
        key = (test, attempt)
        if key in seen or outcome not in {"pass", "fail"}:
            return False
        seen.add(key)
    return seen == EXPECTED


def main():
    retry_passes = [("alpha", 2, "pass"), ("beta", 1, "pass")]
    history = [("alpha", 1, "fail"), *retry_passes]
    other = ("fixture-repo", "nightly-8", "revision-a")
    cases = [
        ("failed attempt and retry retained", history, SCOPE, TERMINAL, True),
        ("all IDs pass but earlier attempt absent", retry_passes, SCOPE, TERMINAL, False),
        ("snapshot alone claims completion", history, SCOPE, None, False),
        ("run still active", history, SCOPE, (SCOPE, "running"), False),
        ("terminal belongs to another run", history, SCOPE, (other, "completed"), False),
        ("snapshot belongs to another run", history, other, TERMINAL, False),
        ("duplicate attempt", history + history[:1], SCOPE, TERMINAL, False),
        ("unexpected attempt", history + [("beta", 2, "pass")], SCOPE, TERMINAL, False),
        ("attempt still active", retry_passes + [("alpha", 1, "running")], SCOPE, TERMINAL, False),
    ]
    for name, rows, scope, terminal, expected in cases:
        snapshot = {"scope": scope, "rows": rows, "completed": True}
        if complete(snapshot, terminal) != expected:
            raise AssertionError(name)
        print(f"ok - {name}")


if __name__ == "__main__":
    main()
