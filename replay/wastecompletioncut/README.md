# Waste report capture cutoff

From the repository root, run `npm --prefix replay test -- wastecompletioncut/capture.test.js` offline. The Shadow job runs the replay package's unfiltered `node --test` command, which discovers the same file.

The fictional collector freezes three run IDs and stamps each receipt on arrival. At second 100 it has one verified zero-minute run and two missing completions. Amber ended at second 98, but its terminal record arrived at second 101. Replaying cutoff 100 still yields the original rows and missing count. A new capture at 101 can verify Amber’s seven minutes. Mica remains unknown in both captures.

This standalone synthetic P1 fixture exercises local capture semantics only. Pilot and production acceptance require separate evidence.
