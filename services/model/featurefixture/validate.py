"""Check the completeness of one normalized synthetic feature record."""

from math import isfinite


FEATURES = ("change_size", "files_touched", "recent_failure_rate")


def validate(features, *, window_start, as_of):
    """Return a reason for each incomplete feature, or an empty dict on success."""
    if type(window_start) is not int or type(as_of) is not int or window_start > as_of:
        raise ValueError("expected an ordered window in integer UTC epoch seconds")
    if not isinstance(features, dict):
        raise ValueError("expected a feature mapping")

    problems = {}
    for name in FEATURES:
        sample = features.get(name)
        if sample is None:
            problems[name] = "missing"
            continue
        if not isinstance(sample, dict):
            problems[name] = "invalid sample"
            continue

        value = sample.get("value")
        observed = sample.get("observed_at")
        if value is None:
            problems[name] = "missing"
        elif type(value) not in (int, float):
            problems[name] = "invalid type"
        elif type(value) is float and not isfinite(value):
            problems[name] = "non-finite"
        elif not 0 <= value <= 1:
            problems[name] = "outside normalized range"
        elif type(observed) is not int:
            problems[name] = "invalid observation time"
        elif observed < window_start:
            problems[name] = "stale"
        elif observed > as_of:
            problems[name] = "future"
    return problems
