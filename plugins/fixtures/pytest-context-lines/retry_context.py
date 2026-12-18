"""Assign synthetic pytest line contexts only after all retries are known."""

from collections import Counter

from observe import FILES


def observe_retries(executions, measurement):
    """Executions are (case, outcome, run context) in execution order."""
    rows = [
        {"case": case, "outcome": outcome, "context": token, "hits": []}
        for case, outcome, token in executions
    ]
    counts = Counter(row["context"] for row in rows)
    hits = {
        token: set() for token, count in counts.items()
        if count == 1 and token and token.endswith("|run")
    }
    complete = measurement is not None and len(hits) == len(rows)
    for source, lines in (measurement or {}).items():
        for contexts in lines.values():
            for token in contexts:
                if not token or token.endswith(("|setup", "|teardown")):
                    continue
                if token not in hits or source not in FILES:
                    complete = False
                    continue
                hits[token].add(FILES[source])

    for row in rows:
        row["hits"] = sorted(hits.get(row["context"], ()))
    return {
        "executions": rows,
        "attribution": "complete" if complete else "unknown",
        "selection_misses": "unknown",
    }
