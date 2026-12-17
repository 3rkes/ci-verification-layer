package wastewindowproof

import (
	"reflect"
	"testing"
	"time"
)

func TestResumeAtFrozenEnd(t *testing.T) {
	for _, tc := range []struct {
		name string
		zone *time.Location
		next string
	}{
		{"UTC", time.UTC, ""},
		{"offset", time.FixedZone("+05:30", 5*3600+30*60), ""},
		{"next cursor", time.UTC, "page-3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := initial()
			r := original()
			r.Start, r.End = start.In(tc.zone), end.In(tc.zone)
			early := r.End.Add(-time.Nanosecond)
			lower := Row{"lower", r.Start}
			last := Row{"last", early}
			page := []Row{{"before", r.Start.Add(-time.Nanosecond)}, lower, last, {"upper", r.End}}

			s.Resume(early, &r, page, tc.next)
			if s.Complete() || s.Expected() != original() || !reflect.DeepEqual(s.Rows(), []Row{known}) {
				t.Fatalf("early page changed snapshot: %+v", s)
			}

			s.Resume(r.End, &r, page, tc.next)
			want := original()
			want.Cursor = tc.next
			rows := []Row{known, lower, last}
			if s.Complete() != (tc.next == "") || s.Expected() != want || !reflect.DeepEqual(s.Rows(), rows) {
				t.Fatalf("retry at frozen end: %+v", s)
			}

			if tc.next != "" {
				r.Cursor = tc.next
				s.Resume(r.End, &r, nil, "")
				want.Cursor = ""
			}
			checkCompleted := func() {
				t.Helper()
				if !s.Complete() || s.Expected() != want || !reflect.DeepEqual(s.Rows(), rows) {
					t.Fatalf("wrong completed evidence: %+v", s)
				}
			}
			checkCompleted()
			page[1].ID = "changed input"
			s.Rows()[0].ID = "changed copy"
			checkCompleted()
			s.Resume(tomorrow, &r, []Row{overlap}, "later")
			checkCompleted()
		})
	}
}
