# CLI full-suite fallback fixture

From the repository root with Python 3 and Go 1.23 or newer on PATH, run:

```sh
python3 cli/fixturecheck/check.py
```

The fixture builds the merged CLI offline and invokes its documented command-line
entry point with a NUL-delimited synthetic diff. A loopback responder first
returns a timely subset as a positive control, then a truncated response, then
holds the valid response body until the CLI returns. Both fallback cases require
the exact full-suite instruction, empty stderr, and the original caller-owned
command including option order, a space-containing value and the option terminator.
Only case status is printed.

The recording process models a CI caller. This verifies the CLI's provisional
wire format and synthetic runner arguments. It does not execute pytest, certify
a production adapter or the shared selection.v1 protocol, measure the exact
deadline, or establish customer savings, readiness or miss rates.
