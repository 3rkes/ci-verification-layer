# Synthetic replay screening audit

From the repository root run `node replay/screenaudit/audit.js` to print the
aggregate and `npm_config_offline=true bash .github/scripts/run-area-tests.sh replay/screenaudit`
to reproduce the shadow job's package discovery and tests.

Each gate counts distinct repository/PR pairs. The multiple-gate count requires
a single report failing at least two gates. A PR qualifies if one report passes
every parent screening gate. Identical reports count once and conflicting copies
stop the audit. The omitted-failure lower bound counts failed test attempts on
public, tree-bound reports with a matching synthetic selection decision. Missing
inventory or retries leave the total unknown while preserving observed failures.
All evidence is invented. Real replay, release readiness and savings remain unverified.
