# Exact duration units

This test-local fictional roster attributes test time only when the measured duration and its independent reference convert exactly to the same integer millisecond count. Conversion reads both original observations by value.

| Measurement | Reference | Expected result |
|---|---|---|
| 2 ms | 2 s | Reject: 2 differs from 2000 ms |
| 2 s | 2000 ms | Accept 2000 ms |
| 3000 us | 3 ms | Accept 3 ms |
| 0 ms | 0 s | Accept measured zero |
| 0 ticks | 0 ms | Reject unknown unit |
| 0 ms | 0 (unit missing) | Reject missing unit |
| 1500 us | 1 ms | Reject fractional millisecond |
| 9223372036854776 s | 0 ms | Reject signed 64-bit overflow |

Three verified observations contribute **2000 + 3 + 0 = 2003 ms**. The boundary test also checks the largest safe integer seconds, the microsecond conversion threshold and a negative duration.

From the repository root, run the named cases and the Selection module's hosted Go checks:

```sh
cd services/selection
go test -count=1 -v ./wasteunitboundary -run '^(TestMixedUnitRoster|TestExactConversionBoundaries)$'
go vet ./...
go test -race ./...
```
