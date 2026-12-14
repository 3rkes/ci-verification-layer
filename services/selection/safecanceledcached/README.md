# When a displayed test has a canceled or cached result

A skip needs evidence tied to the exact discovered test and applicable revision. The same display label can appear across attempts. A pass tells us the reported outcome. It supplies no list of paths the test touched. Missing, incomplete or mismatched evidence requires the normal full suite. [Selection contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/api/README.md#L7-L11)

## Worked example (synthetic)

Suppose the diff changes `src/cart.py`. Trusted discovery for repository R, head H, pytest and inventory I contains the exact ID `tests/test_cart.py::test_total[usd]`. Each alternative below displays **cart total**. Assume all other inventory observations are complete.

| Alternative | Evidence for the displayed row | Decision by inspection |
| --- | --- | --- |
| Observed full run | Independent metadata binds R, H, pytest, run 17 and run attempt 1 to a complete full run with complete coverage. Test attempt 1 for the exact ID reports `["src/cart.py"]`. | Select this test because it covered the changed path. |
| Canceled rerun | Run attempt 2 stopped early. The display still shows cart total, and attempt 1's paths are visible in history. | Attempt 2 is partial. Copying attempt 1's event would also mismatch the attempt binding. Run the full suite. |
| Cached result only | A row displays cart total and a cached pass, with no independently bound observation of paths for this test. | Coverage is unknown. Leave it missing and run the full suite. A pass cannot be translated to an empty path list. |

An independently bound, complete measurement of `[]` means zero paths observed for that test. It supplies one coverage input. Always-run rules, recent failures, coverage of unknown code and the remaining selection requirements still apply before any skip. [Event identity and coverage semantics](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/api/README.md#L15) · [Selection requirements](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/api/README.md#L7-L11)

## Reproduce by hand at the pinned revision

1. Read the expected run binding and trusted inventory inputs. Compare repository, head, runner, run and run attempt before matching the exact inventory ID. Within that binding the normalizer keys repeat deliveries by ID and test attempt. [Trusted inputs](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage.go#L17-L39) · [Event matching](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage.go#L195-L225)
2. Trace the canceled row with `Complete=false`. It adds `partial_run` even if some paths arrived. With `CoverageComplete=false`, it adds `incomplete_coverage`. At the return, any reason makes the entire result unusable. [Completeness checks](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage.go#L167-L188) · [Final decision](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage.go#L228-L242)
3. In the checked-in tests, compare a duplicated explicit empty measurement with a missing test and an event lacking coverage. The first preserves a non-nil empty slice. The latter two yield `missing_test` and `unknown_coverage` respectively. Follow the final two flag changes to see the partial-run and incomplete-coverage cases. [Measured empty](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage_test.go#L31-L39) · [Missing and incomplete cases](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage_test.go#L83-L105)

## Deployment requirement

The normalizer consumes trusted metadata and decoded events. It checks their consistency. Establishing that coverage was independently measured for the claimed attempt belongs upstream. A producer that labels cached results as fresh measurements or invents an empty array could supply internally consistent inputs. These code paths do not establish that a deployed producer authenticates provenance or detects cache hits. The example is a hand inspection only. Recorded replay, pilot outcomes, savings and miss rates remain unmeasured here. [Trusted input contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/coverageinput/coverage.go#L17-L39) · [Replay requirements](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/product.md#L20-L33)
