# Terminal receipt fixture

The hosted `shadow` job discovers this private package and prints the named
cases from `terminal.test.cjs`. To reproduce its discovery step locally:

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/safetynet/terminalfixture
```

All inputs are synthetic. A distinct delivery records receipt. Only a separate
terminal result for an identified test on the independently expected run
attempt establishes that a test executed. This models one test and assumes
the independent proof source is trustworthy. Full-suite completeness, miss
accounting, live webhook authentication, provider result collection and
production observer integration remain unverified. The fixture is in-memory
and has no forwarding or dispatch path.
