"""Render an offline review worksheet: python3 preflight.py inputs.json."""

import argparse
import json
from pathlib import Path

UNITS = {
    **{name + "_instance_hours": "instance-hour" for name in
       ("app", "dashboard", "ingest", "postgres", "clickhouse")},
    **{name + "_gib_month": "GiB-month" for name in
       ("postgres", "clickhouse", "objects", "backup")},
    "egress_gib": "GiB",
    "object_requests": "request",
    "queue_operations": "operation",
}

# Logical dependencies for review. These descriptions grant no runtime access.
TOPOLOGY = {
    "app": "D8 metadata, PRs and Actions read; Checks only for own advisory summary. No Contents.",
    "dashboard": "Read tenant-scoped reporting data via application backend.",
    "ingest": "Proposed queue producer; worker appends normalized test events to ClickHouse.",
    "postgres": "Tenant-scoped metadata for organizations, repos, configuration and billing.",
    "clickhouse": "Test events; separate ingest writer and report reader.",
    "objects": "Coverage maps and model artifacts; scope readers and writers by tenant and purpose.",
}


def unique_fields(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate input field")
        result[key] = value
    return result


def worksheet(config):
    if type(config) is not dict or config.keys() != {
        "provider", "region", "provision", "forward_events", "usage"
    }:
        raise ValueError("expected only the five fields in inputs.json")
    if config["provider"] is not None or config["region"] is not None:
        raise ValueError("provider and region must remain null pending O4")
    if config["provision"] is not False or config["forward_events"] is not False:
        raise ValueError("provision and forward_events must be false")
    usage = config["usage"]
    if type(usage) is not dict or usage.keys() != UNITS.keys():
        raise ValueError("usage must contain exactly the quantities in inputs.json")
    if any(type(value) is not int or value < 0 for value in usage.values()):
        raise ValueError("usage requires nonnegative whole units")
    return {
        "status": "offline review only",
        "target": "one US region, pending selection",
        "topology": TOPOLOGY,
        "monthly_cost_rows": [
            {"item": key, "quantity": usage[key], "unit": unit,
             "price_per_unit": None, "subtotal": None}
            for key, unit in UNITS.items()
        ],
        "monthly_total": None,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inputs", type=Path)
    args = parser.parse_args()
    try:
        config = json.loads(args.inputs.read_text(encoding="utf-8"), object_pairs_hook=unique_fields)
        print(json.dumps(worksheet(config), sort_keys=True, indent=2))
    except (ValueError, OSError, RecursionError) as error:
        parser.exit(2, f"invalid plan input: {error}\n")


if __name__ == "__main__":
    main()
