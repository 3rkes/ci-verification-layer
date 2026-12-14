package auditrounding_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/wastereport/auditrounding"
)

func ms(n int64) *int64 { return &n }

func TestReport(t *testing.T) {
	for _, c := range []struct {
		name  string
		input []*int64
		json  string
		text  string
	}{
		{"SumBeforeRounding", []*int64{ms(299), ms(299), nil, ms(0)}, `{"measured_ms":598,"measured_count":3,"unknown_count":1,"duration":"0.01 min"}`, "0.01 min (exact: 598 ms; measured: 3; unknown: 1)"},
		{"SubsecondFallback", []*int64{ms(299)}, `{"measured_ms":299,"measured_count":1,"unknown_count":0,"duration":"299 ms"}`, "299 ms (exact: 299 ms; measured: 1; unknown: 0)"},
		{"HalfUpBoundary", []*int64{ms(300)}, `{"measured_ms":300,"measured_count":1,"unknown_count":0,"duration":"0.01 min"}`, "0.01 min (exact: 300 ms; measured: 1; unknown: 0)"},
		{"MeasuredZero", []*int64{ms(0), nil}, `{"measured_ms":0,"measured_count":1,"unknown_count":1,"duration":"0.00 min"}`, "0.00 min (exact: 0 ms; measured: 1; unknown: 1)"},
		{"UnknownOnly", []*int64{nil}, `{"measured_ms":null,"measured_count":0,"unknown_count":1,"duration":"unknown"}`, "unknown (exact: unknown; measured: 0; unknown: 1)"},
		{"Empty", nil, `{"measured_ms":null,"measured_count":0,"unknown_count":0,"duration":"unknown"}`, "unknown (exact: unknown; measured: 0; unknown: 0)"},
		{"Maximum", []*int64{ms(math.MaxInt64)}, `{"measured_ms":9223372036854775807,"measured_count":1,"unknown_count":0,"duration":"153722867280912.93 min"}`, "153722867280912.93 min (exact: 9223372036854775807 ms; measured: 1; unknown: 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			report, err := auditrounding.Summarize(c.input)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != c.json {
				t.Errorf("JSON = %s, want %s", data, c.json)
			}
			if want := "Synthetic measured duration: " + c.text; report.String() != want {
				t.Errorf("text = %q, want %q", report.String(), want)
			}
		})
	}
}

func TestInvalidDuration(t *testing.T) {
	for name, input := range map[string][]*int64{
		"Negative": {ms(-1)}, "Overflow": {ms(math.MaxInt64), ms(1)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := auditrounding.Summarize(input); err == nil {
				t.Fatal("accepted invalid total")
			}
		})
	}
}
