package gocache

import (
	"reflect"
	"testing"
)

const passes = `{"Package":"p1","Test":"T1","Action":"pass","Elapsed":0.42}
{"Package":"p1","Test":"T2","Action":"pass","Elapsed":0}
`
const cached = `{"Package":"p1","Action":"output","Output":"ok  \tp1\t(cached)\n"}
`
const done = `{"Package":"p1","Action":"pass","Elapsed":0}
`
const failure = `{"Package":"p2","Test":"T1","Action":"fail","Elapsed":0.13}
{"Package":"p2","Action":"output","Output":"FAIL\tp2\t0.130s\n"}
{"Package":"p2","Action":"fail","Elapsed":0.13}
`

func TestInterleavedPackages(t *testing.T) {
	zero := 0.0
	transcript := passes + `{"Package":"p2","Test":"T1","Action":"output","Output":"ok  \tp2\t(cached)\n"}
{"Package":"p2","Test":"T1","Action":"pass","Elapsed":0}
` + cached + done + `{"Package":"p2","Action":"output","Output":"ok  \tp2\t0.000s\n"}
{"Package":"p2","Action":"pass","Elapsed":0}
`
	check(t, observe(transcript, 0), observation{0, map[string]outcome{
		"a13": {"pass", replay, nil},
		"a29": {"pass", replay, nil},
		"b41": {"pass", fresh, &zero},
	}})
}

func TestSiblingFailure(t *testing.T) {
	elapsed := 0.13
	for _, tc := range []struct {
		name, tail string
		source     origin
	}{
		{"cached", cached + done, replay},
		{"truncated JSON", `{"Package":"p1","Action":"output","Output":"ok  \tp1\t(cached)`, unknown},
		{"missing", done, unknown},
		{"missing terminal", cached, unknown},
		{"partial output", `{"Package":"p1","Action":"output","Output":"ok  \tp1\t(cache"}
` + done, unknown},
		{"wrong package", `{"Package":"p1","Action":"output","Output":"ok  \tp2\t(cached)\n"}
` + done, unknown},
		{"conflicting", cached + cached + done, unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check(t, observe(passes+failure+tc.tail, 1), observation{1, map[string]outcome{
				"a13": {"pass", tc.source, nil},
				"a29": {"pass", tc.source, nil},
				"b41": {"fail", fresh, &elapsed},
			}})
		})
	}
}

func TestTruncatedJSON(t *testing.T) {
	check(t, observe(passes+`{"Package":"p1","Action":"output","Output":"ok  \tp1\t(cached)`, 0), observation{0, map[string]outcome{
		"a13": {"pass", unknown, nil},
		"a29": {"pass", unknown, nil},
	}})
}

func TestUnregisteredIdentityIsNotProjected(t *testing.T) {
	input := passes + `{"Package":"p1","Test":"PRIVATE_SENTINEL","Action":"pass","Elapsed":2}
` + cached + done
	got := observe(input, 0)
	if len(got.rows) != 2 || got.rows["a13"].source != replay || got.rows["a29"].source != replay {
		t.Fatalf("only registered aliases should be projected: %+v", got)
	}
}

func check(t *testing.T, got, want observation) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
