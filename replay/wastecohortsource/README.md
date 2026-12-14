# Source traversal provenance

This offline fixture compares two fictional inventories for one cohort. Each lists run-7. A trusted marker in this model is a terminal receipt attributed to the inventory being checked. Receipts and identifiers are handwritten inputs.

With both receipts the verified cohort size is one. Removing the ledger receipt or copying it onto the roster preserves run-7 and leaves completeness and total size unknown. Two empty inventories give verified zero with both receipts and an unknown total with one missing.

From the repository root run `bash .github/scripts/run-area-tests.sh replay/wastecohortsource`. Shadow discovers the package under replay and npm test prints all four named controls. The fixture exercises synthetic evidence only. It establishes no provider behavior or timing, billing, or savings result.
