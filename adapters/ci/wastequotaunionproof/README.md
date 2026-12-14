# Shared allowance reconciliation

Offline review fixture for issue #588, based on `f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf`. Each synthetic dispatch costs one unit. A single allowance sets the budget identity and limit. The dispatch ledger and the two listing receipts are authored separately. Their order carries no meaning.

The check requires one receipt each for runs and jobs, a common budget identity on every record, and a one-to-one match of request IDs and listing assignments. Only aggregate unit counts leave the check. The fixture models neither provider rate-limit behavior nor production collection.

The exact-fit example has two runs charges and two jobs charges. Expected result: four units consumed, zero remaining. With a limit of three the same evidence must fail, although either listing fits alone. Swapping one charge between listings must also fail despite preserving both totals and the global set of IDs.

From the repository root with Node.js 22, run `npm --prefix adapters/ci/wastequotaunionproof test`. No installation is required.
