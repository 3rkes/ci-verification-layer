# When a mixed-language change requires the full suite

A Go repository can use the supported `go test` runner and still contain a changed path that the selector cannot attribute to any test. At launch, GitHub Actions supports Jest, Vitest, pytest and go test. Product rules require the full suite for unknown or new code without coverage, build configuration, lockfile or CI changes, low confidence, an incomplete diff, any error or a three-second timeout. [Launch scope and selection rules](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/product.md#3-selection)

## Repeat the inspection on a fictional checkout

1. Assume a complete changed-path list, runner flavor `go`, and no other full-suite or always-run trigger. Read the CLI runner switch and path loop. An unsupported runner flavor returns the full-suite decision. For `go`, both `src/cart.go` and `native/engine.rs` pass the shown path-component checks. The switch reads the runner field and the loop checks path components. Neither inspects a language suffix. [CLI lines 84–100](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/cli/main.go#L84-L100)
2. On paper, give the selector the complete inventory `[TestCart, TestTax]` and direct coverage `src/cart.go → [TestCart]`, `src/tax.go → [TestTax]`. Supply the single import edge `src/cart.go → native/engine.rs` (importer to dependency). These are invented inputs. [Selector input contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L24-L34)
3. Trace the following two changed-path lists with those inputs held fixed.

| Changed paths | Direct coverage and decision |
| --- | --- |
| `src/cart.go` | The uncovered list is empty. The reverse walk finds no importer of cart. Select `TestCart` and record `outside_changed_coverage_and_reverse_import_closure` for `TestTax`. [Selection and skip rule](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L131-L154) |
| `src/cart.go`, `native/engine.rs` | The engine lookup has zero test IDs. The uncovered list contains only `native/engine.rs`. Return `FullSuite=true`, reason `changed_file_without_direct_coverage`, both inventory tests and zero skips. This return precedes graph traversal, even though the covered cart imports the engine. [Reason constant](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L14-L21) · [Early return](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L103-L129) |

4. Inspect the checked-in control. A covered importer points at an uncovered `.ts` path, and a `.go` path has an explicitly empty coverage entry. The assertion expects both uncovered paths, every test and zero skips. A missing entry and an empty entry both satisfy the selector's zero-length check. [Control assertion](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection_test.go#L81-L94)

## Evidence boundary

The fallback depends on a listed path lacking direct test coverage. These sources establish no extension denylist or Rust runner support. A producer must preserve the complete diff, including the native path. If it silently omitted that path, the selector would see the first row and could not infer the omission. The product requires a full suite for incomplete diffs. This source inspection establishes neither end-to-end delivery of that path nor execution of a native suite. The example is synthetic and supplies no recorded replay, pilot result, savings or miss measurement.
