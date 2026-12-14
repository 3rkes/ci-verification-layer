# P1 synthetic format-role control

This standalone acceptance design checks a pair of private capture handles, in
text-slot then JSON-slot order. Each handle retains the scope, generation and
native writer role recorded at emission. The verifier receives those labels
independently of the bytes. The labels in this exercise model trusted local
capture. Detached bytes alone cannot establish which writer emitted them.

All inputs and results are synthetic. The scope is one fictional partial cohort.
Three rows were observed. Two durations were measured (12 and 8 seconds), and
neither timed row was priced. Full totals and billing are unknown. Each slot
must independently match its expected native role and its own reviewed semantic
literal. The semantic comparison here uses exact bytes for one canonical fixture,
including its final newline. It deliberately makes no claim about alternate
valid serializations. No format sniffing, slot reordering, fallback or source
identifiers are needed.

## Offline reproduction

From the repository root, run the following block in a POSIX shell with Python 3.
It uses only in-memory fixture data. Columns after the case name are scope and
generation binding, both native roles in slot order, both semantic matches in
slot order, and the pair verdict. Every bit is compared with the independent
expected row before printing.

```sh
python3 - <<'PY'
from collections import namedtuple

Handle = namedtuple("Handle", "scope generation role payload")
text = Handle("sample", "A", "text", b"""Cohort: partial
Observed rows: 3
Full cohort total: unknown
Observed seconds: 20
Full duration (seconds): unknown
Actual billing: unknown
Timed among observed rows: 2/3
Priced among observed rows: 0/3
""")
js = Handle("sample", "A", "json", b'{"cohort":"partial","observed_rows":3,"full_cohort_total":null,"observed_seconds":20,"full_duration_seconds":null,"actual_billing":null,"timed_among_observed_rows":"2/3","priced_among_observed_rows":"0/3"}\n')

# Independent reviewed bytes, written without consulting either input handle.
expected_text = (
    b"Cohort: partial\nObserved rows: 3\nFull cohort total: unknown\n"
    b"Observed seconds: 20\nFull duration (seconds): unknown\nActual billing: unknown\n"
    b"Timed among observed rows: 2/3\nPriced among observed rows: 0/3\n"
)
expected_json = (
    b'{"cohort":"partial","observed_rows":3,"full_cohort_total":null,'
    b'"observed_seconds":20,"full_duration_seconds":null,"actual_billing":null,'
    b'"timed_among_observed_rows":"2/3","priced_among_observed_rows":"0/3"}\n'
)

def inspect(left, right):
    checks = (
        left.scope == right.scope == "sample",
        left.generation == right.generation == "A",
        left.role == "text", right.role == "json",
        left.payload == expected_text, right.payload == expected_json,
    )
    return "".join("1" if ok else "0" for ok in (*checks, all(checks)))

cases = [
    ("valid", text, js, "1111111"),
    ("swapped-native-roles", text._replace(role="json"),
     js._replace(role="text"), "1100110"),
    ("swapped-handles", js, text, "1100000"),
    ("swapped-bytes", text._replace(payload=js.payload),
     js._replace(payload=text.payload), "1111000"),
    ("wrong-text-seconds", text._replace(payload=text.payload.replace(b": 20", b": 21")),
     js, "1111010"),
    ("wrong-json-seconds", text,
     js._replace(payload=js.payload.replace(b'"observed_seconds":20', b'"observed_seconds":21')),
     "1111100"),
]
for case, left, right, expected in cases:
    actual = inspect(left, right)
    if actual != expected:
        raise SystemExit(f"{case}: expected {expected}, got {actual}")
    print(case, actual)
PY
```

Expected synthetic output:

```text
valid 1111111
swapped-native-roles 1100110
swapped-handles 1100000
swapped-bytes 1111000
wrong-text-seconds 1111010
wrong-json-seconds 1111100
```
