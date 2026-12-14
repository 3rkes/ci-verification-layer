Run `node cli.cjs --local synthetic.json` from this directory. The name selects the bundled synthetic fixture. The report is one JSON line on stdout. Every other argument sequence exits 2 before loading the fixture or producing a report.

Reproduce the locked suite here with `npm ci --offline --no-audit --no-fund` and `npm test`. From the repository root, run `npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh cli/wasteofflinemode` to exercise Integration discovery for this component.
