# Synthetic UTC job starts

Run `npm ci --offline && npm test` here. Integration discovers the private package under adapters and runs its named Node tests. The fixture uses only Node built-ins.

Supply an independently defined list of unique, nonempty, case-sensitive string IDs, JSON receipts with id and start fields, an as-of instant, and a fixed [lower, upper) UTC interval ending at or before as-of. Output follows expected ID order. A start exactly at as-of is observable. A verified outside row resolves its ID. Unidentified or unexpected receipts make the cohort incomplete while preserving verified rows. A missing, invalid, conflicting or future start leaves its job unknown. Invalid reporting parameters throw.

Input uses Gregorian years 0001–9999 and the exact form YYYY-MM-DDThh:mm:ss, optionally followed by one to three decimal fraction digits after a dot, then Z or ±hh:mm (00:00 through 23:59, excluding -00:00). All digits are ASCII. Calendar days must exist, hours are 00–23 and minutes and seconds 00–59. Whitespace, leap seconds and finer precision are unsupported. Normalization subtracts the signed offset using exact integer milliseconds. Output uses UTC ISO strings with three fraction digits, including extended ISO years if conversion crosses the input year range.

This standalone fixture establishes synthetic reconciliation behavior only. Provider timestamp formats, acquisition, pagination, real cohort membership and production waste reports remain unverified.
