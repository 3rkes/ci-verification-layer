# Exact duration strings at the waste-report handoff

Issue #681 compares two JSON string representations for elapsed time between accounting and rendering. Both candidates below use a hypothetical resolution of one nanosecond. The handoff owners still need to agree on source precision, range, units and versioning. The unit must come from the agreed contract because `"1"` is valid in both representations and differs by a factor of one billion. [Handoff proposal at the reviewed pin](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/waste-evidence-handoff-proposal.md) · [Acquisition and accounting context at the same pin](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wasteacquisitiondesign/README.md)

| Candidate | Canonical spelling of a known value | Reader and renderer cost |
|---|---|---|
| Decimal seconds string | ASCII integer part `0` or a nonzero digit followed by digits. Optional decimal point followed by 1–9 ASCII digits, ending in a nonzero digit. | Seconds can be displayed directly. For arithmetic, split at the point, right-pad the fraction to nine digits, and add its integer value to whole seconds × 1,000,000,000. An absent fraction contributes zero. |
| Integer nanoseconds string | ASCII `0` or a nonzero digit followed by ASCII digits. | Parsing gives the arithmetic unit directly. To display seconds, divide by 1,000,000,000. Pad the remainder to nine digits, trim trailing zeros and omit the point for a zero remainder. |

Validate the entire decoded string before conversion. Both candidates reject signs, whitespace, exponents, leading integer zeros and bare JSON numbers. Seconds also reject `"1.0"` and `"0.0000000001"`. Integer nanoseconds reject `"1.5"`. Compare parsed integers. Lexical ordering would put `"10"` before `"2"`.

In **Go**, distinguish a present JSON null, an absent field and a string before parsing. `math/big.Int` supports the seconds scaling, integer-ns parse, sums and comparisons exactly. A bounded `int64` path needs a check before every multiply or add. In **TypeScript/JavaScript**, check field presence, null and string type before parsing validated digit sequences with `BigInt`. Keep the scaling constant and operands as `bigint`, and emit a canonical string for JSON. Passing through `Number` can lose a nanosecond before the range or retry check runs.

## Independent worked expectations

For this review only, assume the maximum for each known row and subtotal is signed-64-bit maximum **9,223,372,036,854,775,807 ns**, inclusive. The lower bound is zero. Each pair below denotes the same duration under the two candidate contracts.

| Seconds string | Nanoseconds string | Expected result |
|---|---|---|
| `"0.000000001"` | `"1"` | Accept exactly 1 ns. |
| `"9007199.254740992"` | `"9007199254740992"` | Accept 2^53 ns. |
| `"9007199.254740993"` | `"9007199254740993"` | Accept 2^53 + 1 ns as a distinct value. |
| `"9223372036.854775807"` | `"9223372036854775807"` | Accept the hypothetical maximum. |
| `"9223372036.854775808"` | `"9223372036854775808"` | Reject maximum + 1 ns. |

With verified observed time of 9,007,199,254,740,993 ns and verified retry time of 9,007,199,254,740,992 ns, accept. Reverse them and reject because retry exceeds observed by 1 ns. Both integers convert to the same JavaScript `Number`. Require `0 ≤ retry ≤ observed ≤ maximum` whenever retry is known. Reject a negative row before summing, even if later rows would cancel it. For two observed contributions of maximum and 1 ns, each row fits but their sum fails. With bounded arithmetic, reject when `next > maximum - subtotal` before adding. Apply the range check to retry sums too. Reject invalid evidence at the handoff without clamping, wrapping, rounding or replacing an error with null.

A measured 1 ns first attempt with verified attribution gives observed 1 ns and retry `"0"` under either candidate. Remove its attribution and observed stays 1 ns while retry becomes the present JSON literal `null` (text `unknown`). An untimed nonempty roster provides no measured subtotal. A verified complete empty roster supports zero. A missing required field and the string `"null"` both fail validation.

## Offline review

Run these exact commands with Node 22 in any directory. Compare stdout line by line with the fixed expectations below. They use only synthetic literals and integer arithmetic.

```sh
node -e 'for (const [s,f] of [[0n,1n],[9007199n,254740992n],[9007199n,254740993n],[9223372036n,854775807n],[9223372036n,854775808n]]) console.log(String(s*1000000000n+f))'
node -e 'for (const n of [1n,9007199254740992n,9007199254740993n,9223372036854775807n,9223372036854775808n]) console.log(String(n/1000000000n)+"."+String(n%1000000000n).padStart(9,"0"))'
node -e 'const a=2n**53n,b=a+1n,m=2n**63n-1n; console.log(a<=b,b<=a,Number(a)===Number(b),m+1n<=m)'
```

The first command should print the five nanosecond strings in table order without quotes. The second should print the five seconds strings in the same order without quotes. The third should print `true false true false`. These are hand-review expectations. No test or benchmark execution is claimed.
