# Interrupted capture and recount fixture

Issue #599, based on `f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf`. This offline model uses one synthetic window, two ordered observation labels and at most two pages per stream. Each page holds one label. The fixture supplies the terminal or stopped marker independently for each stream. The page bound limits input size and never establishes completion.

`begin()` supplies a fresh in-memory invocation identity. `review()` checks both streams against that invocation and its scope before comparing observations from the beginning. Only matching observations enter the receipt. Completion requires two terminal markers and both full rosters matching the two-label fixture. An interruption leaves the pending extent unknown. A receipt contains only a fixed reason, verified labels and a completion flag. It carries no continuation authority. The model exercises accidental stale or mismatched evidence within one process and assumes trusted fixture construction.

From the repository root with Node 22, run `cd adapters/ci/wastestoppedattempts && npm test`. No install step is needed. The eight named tests use only the Node standard library.
