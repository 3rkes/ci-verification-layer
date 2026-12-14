import assert from "node:assert/strict";
import test from "node:test";
import { attest } from "./quota.js";

const sample = { origin: "A", observedAt: 99, resetAt: 101, limit: 10, remaining: 7 };
const check = changes => attest({ ...sample, ...changes }, 100, "A", "ok");

test("fresh bound quota permits planning only, with no capture or measurements", () => {
  for (const observedAt of [40, 99, 100]) {
    assert.deepEqual(check({ observedAt }), {
      decision: "plan-only", reason: "fresh-quota", capture: "unobserved",
      coverage: "unmeasured", timing: "unmeasured"
    });
  }
});

test("missing, invalid, stale and future times stop planning", () => {
  for (const observedAt of [undefined, null, "99", NaN, -1, 0.5, 39, 101]) {
    assert.equal(check({ observedAt }).decision, "stop");
  }
  for (const resetAt of [undefined, null, "101", NaN, Infinity, 101.5, -1, 98, 99, 100]) {
    assert.equal(check({ resetAt }).decision, "stop");
  }
  for (const now of [undefined, null, -1, 99.5, "100", NaN, Infinity]) {
    assert.equal(attest(sample, now, "A", "ok").decision, "stop");
  }
});

test("quota must be present, consistent and positive", () => {
  for (const value of [undefined, null, -1, "1", 1.5, Infinity, 2 ** 53]) {
    for (const field of ["limit", "remaining"]) {
      assert.equal(check({ [field]: value }).decision, "stop");
    }
  }
  assert.equal(check({ remaining: 11 }).decision, "stop");
  assert.equal(check({ remaining: 0 }).decision, "stop");
  assert.equal(check({ remaining: 10 }).decision, "plan-only");
});

test("one snapshot must bind exactly to the independent origin", () => {
  for (const origin of ["B", "a", " A", "", undefined]) {
    assert.equal(check({ origin }).decision, "stop");
  }
  for (const origin of [undefined, null, "", " "]) {
    assert.equal(attest({ ...sample, origin }, 100, origin, "ok").decision, "stop");
  }
  for (const snapshot of [undefined, null, [sample], [sample, { ...sample, origin: "B" }]]) {
    assert.equal(attest(snapshot, 100, "A", "ok").decision, "stop");
  }
});

test("rate limit is terminal even with fresh, missing or sibling evidence", () => {
  for (const snapshot of [sample, null, { ...sample, origin: "B" }]) {
    assert.deepEqual(attest(snapshot, 100, "A", "rate-limited"), {
      decision: "stop", reason: "rate-limited", capture: "unobserved",
      coverage: "unmeasured", timing: "unmeasured"
    });
  }
  assert.equal(attest(sample, 100, "A", undefined).decision, "stop");
});

test("reset beyond the synthetic hourly interval stops planning", () => {
  const observedAt = 90;
  assert.equal(check({ observedAt, resetAt: observedAt + 30 }).decision, "plan-only");
  assert.equal(check({ observedAt, resetAt: observedAt + 3600 }).decision, "plan-only");
  const beyond = check({ observedAt, resetAt: observedAt + 3601 });
  assert.equal(beyond.decision, "stop");
  assert.equal(beyond.reason, "invalid-reset");
});
