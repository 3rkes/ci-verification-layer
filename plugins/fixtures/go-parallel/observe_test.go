package goparallel

import (
	"reflect"
	"testing"
)

const interleaved = `{"Package":"p","Test":"TestGroup","Action":"run"}
{"Package":"p","Test":"TestGroup/item","Action":"run"}
{"Package":"p","Test":"TestGroup/item","Action":"pause"}
{"Package":"p","Test":"TestGroup/item#01","Action":"run"}
{"Package":"p","Test":"TestGroup/item#01","Action":"pause"}
{"Package":"q","Test":"TestGroup/item","Action":"run"}
{"Package":"p","Test":"TestGroup/item#01","Action":"cont"}
{"Package":"p","Test":"TestGroup/item","Action":"cont"}
{"Package":"q","Test":"TestGroup/item","Action":"pass","Elapsed":0.34}
{"Package":"p","Test":"TestGroup/item#01","Action":"fail","Elapsed":0.21}
`

const child = `{"Package":"p","Test":"TestGroup/item","Action":"pass","Elapsed":0.13}
`
const summaries = `{"Package":"p","Test":"TestGroup","Action":"fail","Elapsed":1.1}
{"Package":"p","Action":"fail","Elapsed":1.5}
`

func TestParallel(t *testing.T) {
	passed := outcome{Runs: 1, Result: "pass", Seconds: 0.13, HasElapsed: true}
	for _, tc := range []struct {
		name, tail string
		status     int
		first      outcome
		uncertain  bool
	}{
		{"reverse resume", child + summaries, 1, passed, false},
		{"missing terminal", summaries, 7, outcome{Runs: 1, Result: "unresolved"}, true},
		{"unknown package", child + summaries + `{"Package":"z","Test":"TestGroup/item","Action":"pass"}`, 0, passed, true},
		{"truncated input", child + summaries + `{"Action":`, 2, passed, true},
		{"later repeat cannot erase failure", child + `{"Package":"p","Test":"TestGroup/item#01","Action":"run"}
{"Package":"p","Test":"TestGroup/item#01","Action":"pass","Elapsed":0.01}`, 1, passed, true},
		{"conflicting terminal", child + `{"Package":"p","Test":"TestGroup/item#01","Action":"pass"}`, 1, passed, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := observe(interleaved+tc.tail, tc.status)
			want := report{
				NativeStatus:     tc.status,
				Uncertain:        tc.uncertain,
				CompleteVerified: false, ZeroMissesVerified: false,
				ByAlias: map[string]outcome{
					"a7": tc.first,
					"b4": {Runs: 1, Result: "fail", Seconds: 0.21, HasElapsed: true},
					"c9": {Runs: 1, Result: "pass", Seconds: 0.34, HasElapsed: true},
				},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}
