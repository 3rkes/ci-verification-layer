package wastehistoryfetch

import "testing"

// Exercise the same row decoder that pages calls before ListJobAttempts
// validates intervals or clears an unusable end in the returned observation.
func TestReplayPreservesEndpointTokens(t *testing.T) {
	const nine = "2026-11-01T00:00:00.000000001Z"
	const ten = "2026-11-01T00:00:00.0000000011Z"
	const earlier = "2026-10-31T23:59:59Z"

	for _, tc := range []struct {
		name, start, end string
	}{
		{"nine_digit_start", nine, nine},
		{"ten_digit_start", ten, nine},
		{"ten_digit_end", nine, ten},
		{"missing_end", nine, ""},
		{"reversed_end", nine, earlier},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := []byte(`{"ID":"1","Status":"completed","Start":"` + tc.start + `","End":"` + tc.end + `","Runner":"linux"}`)
			var job Job
			if err := decodeExact(row, &job); err != nil {
				t.Fatalf("decode fixture row: %v", err)
			}
			if job.Start != tc.start || job.End != tc.end {
				t.Fatalf("decoded endpoints (%q, %q), want (%q, %q)", job.Start, job.End, tc.start, tc.end)
			}
		})
	}
}
