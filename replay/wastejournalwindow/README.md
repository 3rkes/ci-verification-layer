# Delayed journal row audit

This offline benchmark uses four synthetic arrivals in a fixed order. Event ticks in [10, 20) qualify. Arrival sequence independently bounds what was known at each receipt. For each eligible ID the latest visible arrival supplies the value, retaining first-seen ID order.

| Through arrival | Exact transcript (ID, seconds) | SHA-256 receipt |
| --- | --- | --- |
| 3 | `[["a",0],["b",null]]` | `94a79fe7826fa3c1a06e30d79ab780299d08f27d00adcd2657b98c22f8fb615d` |
| 4 | `[["a",0],["b",4]]` | `54d76ed50ce44c52fd163c557614f46f84a18efd7829bb5c6140326dd76ae4d2` |

The tick-20 row is outside both windows. At cutoff 3, a has a measured zero and b has an unknown duration. The fourth arrival corrects b at tick 19. Replaying through arrival 3 still reproduces the first receipt. Even if somebody rewrites b under cutoff 3, the modified transcript fails the original receipt comparison.

To reproduce, run `cd replay && node --test wastejournalwindow/journal.test.mjs`. The shadow job discovers both controls through replay's existing `node --test` script. The digest covers compact UTF-8 JSON encoding of the ordered array containing the format tag, start tick, exclusive end tick, arrival cutoff and exact transcript string. The two controls pin both transcripts and both digests.
