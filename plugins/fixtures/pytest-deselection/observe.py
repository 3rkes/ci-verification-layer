"""Reduce synthetic notifications after successful collection."""


def observe(collected, batches, reports, exit_status):
    """Accept unique item IDs, pytest_deselected batches and final (ID, outcome) pairs."""
    items = tuple(collected)
    known = set(items)
    notifications = dict.fromkeys(item for batch in batches for item in batch)
    filtered = notifications.keys()
    outcomes = {}
    for item, outcome in reports:
        outcomes.setdefault(item, set()).add(outcome)

    conflicts = (filtered | outcomes.keys()) - known
    conflicts.update(filtered & outcomes.keys())
    for item, values in outcomes.items():
        if len(values) != 1 or not values <= {"passed", "failed", "skipped"}:
            conflicts.add(item)

    # Failure evidence survives even a contradictory report or unknown ID.
    failed = {item for item, values in outcomes.items() if "failed" in values}
    executed = (known - filtered).intersection(outcomes)
    skipped = {item for item in executed if outcomes[item] == {"skipped"}}
    complete = (
        bool(known)
        and len(items) == len(known)
        and not filtered
        and not conflicts
        and executed == known
        and exit_status == (1 if failed else 0)
    )

    order = dict.fromkeys((*items, *outcomes, *notifications))
    aliases = {item: f"case-{i}" for i, item in enumerate(order, 1)}

    def summarize(group):
        return tuple(alias for item, alias in aliases.items() if item in group)

    return {
        "exit_status": exit_status,
        "deselected": summarize(filtered & known),
        "executed": summarize(executed),
        "skipped": summarize(skipped),
        "failed": summarize(failed),
        "conflicts": summarize(conflicts),
        "full_run_complete": complete,
        # Without a selection baseline even a complete run cannot measure misses.
        "misses": None,
    }
