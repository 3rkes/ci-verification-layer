"""Render the bundled synthetic storage-service checklist."""

import json
from pathlib import Path

SERVICES = ("postgres", "clickhouse", "object_storage")
FIXTURE = Path(__file__).with_name("fixture.json")


def checklist(records):
    if not isinstance(records, dict) or records.keys() - set(SERVICES):
        raise ValueError("expected a mapping of known services")
    rows = []
    for service in SERVICES:
        if service not in records:
            status = "missing_input"
        else:
            record = records[service]
            if not isinstance(record, dict) or record.keys() != {"online", "evidence"}:
                raise ValueError(f"{service}: expected online and evidence")
            online, evidence = record["online"], record["evidence"]
            if type(online) is not bool or evidence not in (None, "passed", "failed"):
                raise ValueError(f"{service}: invalid synthetic observation")
            if not online:
                if evidence is not None:
                    raise ValueError(f"{service}: offline observation contains evidence")
                status = "offline"
            elif evidence is None:
                status = "evidence_unavailable"
            else:
                status = f"fixture_{evidence}"
        rows.append(f"{service}: {status}")
    return "\n".join(["Synthetic service readiness checklist", *rows])


if __name__ == "__main__":
    print(checklist(json.loads(FIXTURE.read_text(encoding="utf-8"))))
