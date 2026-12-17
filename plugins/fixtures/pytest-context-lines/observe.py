"""Reduce one synthetic measurement covering both cases, entirely in memory."""

CALLS = {"alpha|run": "A", "beta|run": "B"}
FILES = {"one.py": "F1", "two.py": "F2"}
IGNORED = {"", "alpha|setup", "alpha|teardown", "beta|setup", "beta|teardown"}


def observe(measurement, exit_status):
    """None means missing. Unknown attribution leaves known hits as lower bounds."""
    hits = {case: set() for case in CALLS.values()}
    complete = measurement is not None
    for source, lines in (measurement or {}).items():
        file_alias = FILES.get(source)
        if file_alias is None:
            complete = False
            continue
        for contexts in lines.values():
            for token in contexts:
                if token in IGNORED:
                    continue
                case = CALLS.get(token)
                if case is None:
                    complete = False
                else:
                    hits[case].add(file_alias)

    return {
        "exit_status": exit_status,
        "attribution": "complete" if complete else "unknown",
        "hits": {case: sorted(files) for case, files in hits.items()},
    }
