# Synthetic change attribution

Pass the explicitly recorded categories for a single synthetic change to `Classify`. The result is one string: `agent`, `human`, or `unknown`. An exact duplicate agrees with the original record. Every contributing record must explicitly agree for attribution. Preserve unknown as its own category.

From the repository root run `.github/scripts/run-area-tests.sh services/selection services/model`. For the named offline suite run `(cd services/selection && GOPROXY=off go test -count=1 -v ./wasteagent -run '^TestSyntheticProvenance$')`.

The fixtures hold author and message constant across cases. These tests exercise the local classification rule and its category-only output. They cannot establish provenance for historical changes, validate a live report or selector, measure misses, or establish billing or realized savings.
