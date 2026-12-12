# Launch selection safety fixture

These team-authored synthetic cases exercise the rules in [Product §3](../../../../docs/product.md#3-selection). Each case uses one runner's inventory and policy in `cases.json`. IDs are opaque discovery values, sorted lexicographically in the expected lists. The fixture records IDs only, omitting the wire envelope and runner selector types.

Each cart edit has one covering test (cart), one unrelated recent failure (login), and one unrelated always-run test (smoke). Only user can be skipped. Assume complete matching evidence for the listed paths, no additional import edges, and confidence above the configured cutoff. The new Python path has no coverage entry. The absent-ID case adds a required Go test to policy that discovery cannot resolve.

Build config, lockfile and CI edits each independently require a normal full job. Missing coverage or an unresolved required ID also overrides any candidate subset. Both lists are empty on fallback because the runner executes its normal suite. These expectations describe synthetic inputs only.

## Check the expected values

From the repository root run this Python 3 standard-library check. Compare the first three inventory IDs against their evidence in each suite. The fourth is the sole explained skip. Each fallback below pins its changed path and reason independently of the JSON.

```sh
python3 - <<'PY'
import json
from pathlib import Path

data = json.loads(Path("services/selection/testdata/launch-safety/cases.json").read_text())
cases = {case["name"]: case for case in data["cases"]}
assert len(data["cases"]) == len(cases) == 8
for runner, ext in [("jest", "ts"), ("pytest", "py"), ("go", "go")]:
    suite = data["suites"][runner]
    case = cases[runner + "-subset"]
    cart, login, smoke, user = suite["inventory"]
    assert suite["inventory"] == sorted(set(suite["inventory"]))
    path = "src/cart." + ext
    assert case["runner"] == runner and case["changed_files"] == [path]
    assert suite["coverage"] == {path: [cart]}
    assert suite["recently_failed"] == [login] and suite["always_run"] == [smoke]
    assert case["expected"] == {
        "full_suite": False, "selected": [cart, login, smoke],
        "skipped": [{"test_id": user, "reason": {"rule": "outside_coverage_and_import_graph"}}],
    }

for name, runner, path, reason in [
    ("build-config", "jest", "tsconfig.json", "unsafe_change"),
    ("lockfile", "jest", "package-lock.json", "unsafe_change"),
    ("ci", "go", ".github/workflows/tests.yml", "unsafe_change"),
    ("uncovered", "pytest", "src/new.py", "missing_evidence"),
    ("absent-always-run", "go", "src/cart.go", "unknown_selector"),
]:
    case = cases[name]
    assert case["runner"] == runner and case["changed_files"] == [path]
    assert case["expected"] == {
        "full_suite": True, "fallback_reason": reason, "selected": [], "skipped": [],
    }
assert "src/new.py" not in data["suites"]["pytest"]["coverage"]
assert cases["absent-always-run"]["additional_always_run"] == ["example.test/shop::TestRetired"]
assert "example.test/shop::TestRetired" not in data["suites"]["go"]["inventory"]
print("8 synthetic launch-safety cases passed")
PY
```
