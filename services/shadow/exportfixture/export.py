"""Emit evidence for the bundled synthetic shadow run."""
import json

RECORDS = (
    {"selected": True, "failed": True, "input": {"selector": "FAKE_PRIVATE_SELECTOR"}},
    {"selected": False, "failed": True, "logs": [{"line": "FAKE_PRIVATE_LOG"}]},
    {"selected": False, "failed": False, "input": {"nested": ["FAKE_PRIVATE_INPUT"]}},
)


def evidence():
    if not isinstance(RECORDS, (list, tuple)):
        raise ValueError("records must be a list or tuple")

    for row in RECORDS:
        if not isinstance(row, dict) or not all(
            isinstance(row.get(field), bool) for field in ("selected", "failed")
        ):
            raise ValueError("selected and failed must be booleans")

    return {
        "counts": {
            "total": len(RECORDS),
            "selected": sum(row["selected"] for row in RECORDS),
            "misses": sum(row["failed"] and not row["selected"] for row in RECORDS),
        },
        "scope": "synthetic-shadow",
        "safe_ids": ["fixture-run-001"],
    }


if __name__ == "__main__":
    print(json.dumps(evidence(), sort_keys=True))
