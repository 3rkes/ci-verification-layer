package wasteflake

import "testing"

func TestRetryAttribution(t *testing.T) {
	k := Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "tests/test_user.py::test_login", 1}
	eight, five := int64(8), int64(5)
	failure := Observation{k, "failed", "2026-11-01T10:00:00Z", &eight, nil}
	pass := Observation{k, "passed", "2026-11-01T10:00:01Z", &five, nil}
	pass.TestAttempt++
	events := []Observation{failure, pass, failure}
	unknown := Attribute(events, nil)
	if !unknown.Incomplete || unknown.KnownFlakyMS != nil || len(unknown.Entries) != 2 || unknown.Entries[k].Redeliveries != 1 {
		t.Fatalf("unknown: %+v", unknown)
	}
	classified := map[Key]string{k: "flaky"}
	measured := Attribute(events, classified)
	if measured.KnownFlakyMS == nil || *measured.KnownFlakyMS != 8 || measured.Entries[k].Observations[0].Result != "failed" || measured.Entries[pass.Key].Observations[0].Result != "passed" {
		t.Fatalf("classified: %+v", measured)
	}
	conflict := pass
	conflict.Key = k
	for _, pair := range [][]Observation{{failure, conflict}, {conflict, failure}} {
		r := Attribute(pair, classified)
		obs := r.Entries[k].Observations
		if !r.Incomplete || r.KnownFlakyMS != nil || len(obs) != 2 || obs[0].Result != pair[0].Result || obs[1].Result != pair[1].Result {
			t.Fatalf("conflict: %+v", r)
		}
	}
	missing := failure
	missing.DurationMS = nil
	r := Attribute([]Observation{missing}, classified)
	if !r.Incomplete || r.KnownFlakyMS != nil || len(r.Entries[k].Observations) != 1 {
		t.Fatalf("missing duration: %+v", r)
	}
	missing.TestAttempt = 0
	r = Attribute([]Observation{missing}, classified)
	if !r.Incomplete || len(r.MissingIdentity) != 1 || r.MissingIdentity[0].Result != "failed" {
		t.Fatalf("missing identity: %+v", r)
	}
}
