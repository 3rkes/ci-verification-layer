# Standalone P1 report: local evidence byte envelope (#778)

This synthetic worksheet asks whether a local reader has obtained one complete
UTF-8 JSON object within a hypothetical byte budget. The two budgets (16 and
32 bytes) and the object member are illustrative. Neither budget nor the
report schema is selected here. The observations concern local framing only;
they supply no measured provider evidence.

## Hand-worked expectations

Start with `{"note":"é"}`, using literal U+00E9 (UTF-8 C3 A9), no BOM or
newline. Eleven ASCII characters and one two-byte character occupy 13 bytes.
For each budget B, append B − 13 ASCII spaces. This makes one valid JSON
document exactly B bytes long. Append one LF to make its over-limit partner.
Both documents decode to the same object. The first B bytes of the partner
are byte-for-byte the exact specimen. Its character count is only B.

| Budget | Suffix after closing brace | Bytes | Characters | Expected envelope decision |
| ---: | --- | ---: | ---: | --- |
| 16 | 3 spaces | 16 | 15 | accept after EOF |
| 16 | 3 spaces, LF | 17 | 16 | refuse before decoding |
| 32 | 19 spaces | 32 | 31 | accept after EOF |
| 32 | 19 spaces, LF | 33 | 32 | refuse before decoding |

A full B-byte read alone leaves both decisions possible. For a blocking local
binary file, request at most B+1 bytes. A short result establishes EOF with
this buffered file API. B+1 bytes establish overflow even if more bytes follow.
For raw streams that allow short reads, accumulate up to B+1 or confirmed EOF.
Fail closed on I/O, UTF-8 or parsing errors. Within budget, parse the whole
document, including trailing whitespace, and require a single object.
Input buffering and decoded storage are O(B), independent of file length.

## Offline reproduction

From the repository root, run this manual observation with Python 3. It uses
temporary binary files and the standard library. The prefix column models a
reader that silently discards the next byte. Compare the output directly
with the independently calculated table above.

```sh
python3 - <<'PY'
import json
from tempfile import TemporaryFile

def object_at_eof(data):
    try:
        return isinstance(json.loads(data.decode("utf-8")), dict)
    except (UnicodeError, ValueError):
        return False

print("budget bytes chars whole_object prefix_object decision")
for budget in (16, 32):
    core = '{"note":"\u00e9"}'.encode("utf-8")
    exact = core.ljust(budget, b" ")
    for specimen in (exact, exact + b"\n"):
        with TemporaryFile("w+b") as source:
            source.write(specimen)
            source.seek(0)
            sample = source.read(budget + 1)
        if len(sample) > budget:
            decision = "refuse"
        elif object_at_eof(sample):
            decision = "accept"
        else:
            decision = "refuse"
        print(budget, len(specimen), len(specimen.decode("utf-8")),
              object_at_eof(specimen), object_at_eof(sample[:budget]), decision)
PY
```

Expected output:

```text
budget bytes chars whole_object prefix_object decision
16 16 15 True True accept
16 17 16 True True refuse
32 32 31 True True accept
32 33 32 True True refuse
```
