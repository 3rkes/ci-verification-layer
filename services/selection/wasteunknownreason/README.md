# Synthetic unassigned waste evidence

The fixture counts synthetic unassigned occurrences, keyed by ID and attempt. Identical redelivery counts once. A retry has a distinct attempt. Only positive bucket counts appear in the JSON object. Each observed occurrence contributes once, including those with incomplete evidence. An empty input emits `{}`. The output contains no duration or unrelated-work measurement.

The first applicable reason across all deliveries wins.

1. `foreign_binding` applies when any nonempty binding differs from the local binding.
2. `conflict` applies when deliveries disagree or explicitly report conflict.
3. `missing` applies when binding or reason is absent or a reason explicitly reports missing evidence.
4. `unsupported` covers every remaining reason.

The five-occurrence control emits `{"conflict":1,"foreign_binding":1,"missing":2,"unsupported":1}` in both arrival orders and after redelivery. Run it offline from the repository root.

```sh
(cd services/selection && go test -race -count=1 -v ./wasteunknownreason -run '^TestBoundedUnassignedReasons$')
```
