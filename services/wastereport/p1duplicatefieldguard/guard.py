"""Standalone synthetic P1 wire acceptance specimen."""
import json
import sys


def unique_object(pairs):
    fields = {}
    for key, value in pairs:
        if key in fields:
            if key not in {"version", "projection", "verification", "coverage"}:
                raise ValueError("duplicate field")
            raise ValueError(f"duplicate field: {key}")
        fields[key] = value
    return fields


def accept(raw):
    data = json.loads(raw, object_pairs_hook=unique_object)
    if not isinstance(data, dict) or data.keys() != {"version", "projection", "verification"}:
        raise ValueError("invalid envelope fields")
    if data["version"] != "synthetic-v1":
        raise ValueError("unsupported version")
    for section in ("projection", "verification"):
        fields = data[section]
        if not isinstance(fields, dict) or fields.keys() != {"coverage"}:
            raise ValueError(f"invalid {section} fields")
        if fields["coverage"] not in ("partial", "complete"):
            raise ValueError("invalid coverage")
    coverage = data["projection"]["coverage"]
    if coverage != data["verification"]["coverage"]:
        raise ValueError("coverage mismatch")
    return coverage


if __name__ == "__main__":
    try:
        coverage = accept(sys.stdin.read())
    except RecursionError:
        sys.exit("coverage input too deeply nested")
    except ValueError as error:
        sys.exit(str(error))
    print(f"Synthetic coverage: {coverage}")
