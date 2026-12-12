Closes #

**Owner:** dot-N  ·  **Folders changed:**

## What changed

## Done-when check
- [ ] Every "done when" line of the issue is met (say how)

## Product rules
- [ ] Fail safe: any error, 3 s timeout or low confidence runs the full suite
- [ ] No customer code executed
- [ ] No new permission (or a recorded, owner-approved decision is linked)
- [ ] Misses counted honestly, nothing excluded or rounded
- [ ] CI-specific code stays behind `adapters/ci/`
- [ ] Every skipped test has a stored reason
- [ ] No secrets, tokens or customer data (this repo is public)

## Selection logic changes only
Replay result against recorded PR history (savings and misses, before and after):
