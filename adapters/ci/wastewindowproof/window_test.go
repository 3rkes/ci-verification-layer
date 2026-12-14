package wastewindowproof

import (
	"reflect"
	"testing"
	"time"
)

var end = time.Date(2026, 12, 14, 9, 1, 2, 345, time.UTC)
var start = end.AddDate(0, 0, -30)
var tomorrow = end.AddDate(0, 0, 1)
var known = Row{"first", start.Add(48 * time.Hour)}
var overlap = Row{"continuation", start.Add(72 * time.Hour)}

func initial() Snapshot { return Start(42, end, "page-2", []Row{known}) }
func original() Receipt { return Receipt{42, start, end, "page-2"} }

func rejected(t *testing.T, receipt *Receipt) {
	t.Helper()
	s := initial()
	s.Resume(tomorrow, receipt, []Row{overlap}, "")
	if s.Complete() || s.Expected() != original() || !reflect.DeepEqual(s.Rows(), []Row{known}) {
		t.Fatalf("rejected page changed snapshot: %+v", s)
	}
}

func TestAbsentReceipt(t *testing.T) { rejected(t, nil) }

func TestWrongRepository(t *testing.T) {
	r := original()
	r.RepositoryID++
	rejected(t, &r)
}

func TestWrongCursor(t *testing.T) {
	r := original()
	r.Cursor = "page-3"
	rejected(t, &r)
}

func TestWrongStart(t *testing.T) {
	r := original()
	r.Start = r.Start.Add(time.Nanosecond)
	rejected(t, &r)
}

func TestWrongEnd(t *testing.T) {
	r := original()
	r.End = r.End.Add(time.Nanosecond)
	rejected(t, &r)
}

func TestShiftedThirtyDayWindowWithOverlappingRows(t *testing.T) {
	shifted := Start(42, tomorrow, "page-2", nil).Expected()
	rejected(t, &shifted)
}

func TestOriginalWindowNextDay(t *testing.T) {
	s := initial()
	r := original()
	s.Resume(tomorrow, &r, []Row{overlap}, "page-3")
	r.Cursor = "page-3"
	if s.Expected() != r || s.Complete() || !reflect.DeepEqual(s.Rows(), []Row{known, overlap}) {
		t.Fatalf("original page or interval lost: %+v", s)
	}
	s.Resume(tomorrow, &r, nil, "")
	if !s.Complete() {
		t.Fatal("original terminal page did not certify complete")
	}
}

func TestHalfOpenBoundaries(t *testing.T) {
	s := initial()
	r := original()
	lower := Row{"lower", start}
	inside := Row{"inside", end.Add(-time.Nanosecond)}
	s.Resume(tomorrow, &r, []Row{{"before", start.Add(-time.Nanosecond)}, lower, inside, {"upper", end}}, "")
	if !s.Complete() || !reflect.DeepEqual(s.Rows(), []Row{known, lower, inside}) {
		t.Fatalf("wrong boundary result: %+v", s)
	}
}

func TestContinuationCursorSelfLoop(t *testing.T) {
	s := initial()
	r := original()
	s.Resume(tomorrow, &r, []Row{overlap}, r.Cursor)
	if s.Complete() || s.Expected() != r || !reflect.DeepEqual(s.Rows(), []Row{known}) {
		t.Fatalf("self-loop changed snapshot: %+v", s)
	}
}

func TestContinuationCursorCycle(t *testing.T) {
	s := initial()
	r := original()
	s.Resume(tomorrow, &r, []Row{overlap}, "page-3")
	current := r
	current.Cursor = "page-3"
	s.Resume(tomorrow, &current, []Row{{"cycle", overlap.At}}, r.Cursor)
	if s.Complete() || s.Expected() != current || !reflect.DeepEqual(s.Rows(), []Row{known, overlap}) {
		t.Fatalf("cycle changed accepted prefix: %+v", s)
	}
}

func TestReplayedContinuationReceipt(t *testing.T) {
	s := initial()
	r := original()
	s.Resume(tomorrow, &r, []Row{overlap}, "page-3")
	s.Resume(tomorrow, &r, []Row{{"replay", overlap.At}}, "")
	if s.Complete() || s.Expected().Cursor != "page-3" || !reflect.DeepEqual(s.Rows(), []Row{known, overlap}) {
		t.Fatalf("replayed receipt changed accepted prefix: %+v", s)
	}
}
