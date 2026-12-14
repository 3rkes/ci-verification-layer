# P1 worksheet · second artifact unavailable on reopen

A reader follows one generation pointer to a text/JSON pair. Start each invocation
with generation A selected, then stage B privately. A and B have different
payloads so that either half of a mixed-generation read is visible. The only
injected difference is whether B's JSON path still exists after staging and
sync. The pointer is read afresh to inspect the pair visible to a reader.

## Hand-derived expectations

Read each row from left to right. Both file syncs and the staging directory
sync have completed before the first reopen. Text B returns `total=7` in
both rows. Each native artifact must independently match its expected bytes.

| JSON B on reopen | Verified roles | Newly accepted | Synthetic timing verdict | Selected pair after return (text / JSON) |
|---|---|---|---|---|
| Missing | text only | none | none | A: `total=3` / `{"total":3}` |
| Returns `{"total":7}` | text and JSON | B | pass | B: `total=7` / `{"total":7}` |

The fixed clock endpoints are 100 and 999 seconds. Their difference is 899,
below the strict 900-second threshold. Only the complete pair reaches the
synthetic stop event. In the missing-file row, elapsed time and a timing verdict
must both be absent, even though the positive row would pass with those inputs.
A's two stored byte strings end in LF and must still be identical in both cases.

## Reproduce offline

From the repository root on Linux with Python 3 and a writable temporary
directory, paste this block. It creates two fresh local directories and prints
the observations for comparison with the table. The pointer history records
every selection in this single-reader worksheet.

```sh
python3 - <<'PY'
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory

def sync_directory(directory):
    fd = os.open(directory, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)

def stage(directory, pair):
    directory.mkdir()
    for role, payload in pair.items():
        with (directory / role).open("xb") as f:
            f.write(payload)
            f.flush()
            os.fsync(f.fileno())
    sync_directory(directory)

def select(root, generation, history):
    pending = root / "pending"
    pending.write_text(generation, encoding="ascii")
    pending.replace(root / "selected")
    history.append(generation)

def read_pair(directory):
    return [(directory / role).read_bytes() for role in ("text", "json")]

def invoke(root, missing, history):
    candidate = root / "B"
    stage(candidate, {"text": b"total=7\n", "json": b'{"total":7}\n'})
    if missing:
        (candidate / "json").unlink()
    verified = []
    for role, expected in [("text", b"total=7\n"), ("json", b'{"total":7}\n')]:
        try:
            payload = (candidate / role).read_bytes()
        except FileNotFoundError:
            print(role, "unavailable on reopen")
            return verified, {}
        if payload != expected:
            return verified, {}
        verified.append(role)
    select(root, "B", history)
    elapsed = 999 - 100
    return verified, dict(accepted="B", elapsed=elapsed,
                          timing="pass" if elapsed < 900 else "fail")

for missing in (True, False):
    with TemporaryDirectory() as tmp:
        root = Path(tmp)
        history = []
        stage(root / "A", {"text": b"total=3\n", "json": b'{"total":3}\n'})
        select(root, "A", history)
        verified, exposed = invoke(root, missing, history)
        selected = (root / "selected").read_text(encoding="ascii")
        print("verified", verified, "exposed", json.dumps(exposed, sort_keys=True))
        print("history", history, "selected", selected, read_pair(root / selected))
        print("original", read_pair(root / "A"))
PY
```

For the missing-file row, look for `json unavailable on reopen`, verified roles
`['text']`, an empty exposed object, and history `['A']`. An early selection of
B would appear in history even if the pointer were later restored. For the
successful row, expect both verified roles, accepted B, elapsed 899, timing
pass, and history `['A', 'B']`. Compare both byte strings on the selected and
original lines with the table, including their trailing LF.

This models the local publication gate only. Crash recovery, concurrent
readers, production storage and [D14](../../../docs/decisions.md#d14--one-public-waste-report-acceptance-run)
timing are outside the worksheet.
