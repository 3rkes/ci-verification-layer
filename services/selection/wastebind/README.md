# Synthetic waste attribution

From the repository root run:

```sh
(cd services/selection && go test -count=1 -v ./wastebind)
.github/scripts/run-area-tests.sh services/selection services/model
```

The first command checks a test-only join. A separately supplied expected repository, tested tree, run, attempt and opaque test ID must identify exactly one changed-path record and one observation. Each changed-path record carries the fixture's explicit test association. The join does not infer coverage from filenames. Wrong keys on either or both sides, absent rows, missing paths or duration, and duplicate matching records leave the attribution unassigned with no duration. A recorded zero is a valid observation.

The second command runs the existing selection-area workflow entry point. The fixtures establish only matching behavior for team-authored inputs. The paths and test duration are synthetic facts. They do not establish test relevance, causation, production coverage, billed cost, wall time saved, realized savings or miss rates. There is no model, live graph, selection decision or recorded replay in this package.
