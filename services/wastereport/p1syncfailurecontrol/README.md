# Synthetic P1 JSON file sync failure

This in-memory control covers the file-sync gate for one standalone report pair.
Directory sync is a separate durability boundary outside this model.

| Synthetic generation | Expected outcome |
|---|---|
| g1, already accepted | The pointer resolves to the original text and JSON. |
| g2, text written and synced, JSON written but its file sync throws | Publication fails. Pointer history remains exactly g1, and both original files retain their bytes. |
| g3, fresh staging on the same writer, both syncs succeed | Publication succeeds locally. Pointer history is exactly g1, g3. The accepted pair contains both g3 payloads. |

From the repository root, with Node and npm installed, run the Platform dispatcher offline:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false \
  .github/scripts/run-area-tests.sh services/wastereport/p1syncfailurecontrol
```

Expect two named passes and zero skips. For the negative control, insert
`if (id === 'g2') writer.accept(id);` immediately before the call to
`writer.syncFile(id, format);` in a disposable copy. Run the same command there.
Both pointer-history assertions must fail and the dispatcher must exit nonzero.
