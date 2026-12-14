// Package wastewindowproof models synthetic, offline run-history pagination.
package wastewindowproof

import "time"

type Receipt struct {
	RepositoryID uint64
	Start, End   time.Time
	Cursor       string
}

type Row struct {
	ID string
	At time.Time
}

type Snapshot struct {
	expected Receipt
	seen     map[string]bool
	rows     []Row
	complete bool
}

// Start records the original UTC interval and the cursor following the first page.
func Start(repositoryID uint64, end time.Time, cursor string, first []Row) Snapshot {
	end = end.UTC()
	s := Snapshot{expected: Receipt{repositoryID, end.AddDate(0, 0, -30), end, cursor}}
	s.seen = map[string]bool{cursor: true}
	s.add(first)
	return s
}

func (s *Snapshot) add(rows []Row) {
	for _, row := range rows {
		if !row.At.Before(s.expected.Start) && row.At.Before(s.expected.End) {
			s.rows = append(s.rows, row)
		}
	}
}

// Resume consumes a synthetic page at the supplied invocation time. An empty
// next cursor on an accepted page certifies the end of this interval.
func (s *Snapshot) Resume(invokedAt time.Time, receipt *Receipt, rows []Row, next string) {
	e := s.expected
	if s.complete || e.RepositoryID == 0 || e.Cursor == "" || invokedAt.Before(e.End) ||
		receipt == nil || receipt.RepositoryID != e.RepositoryID || receipt.Cursor != e.Cursor ||
		!receipt.Start.Equal(e.Start) || !receipt.End.Equal(e.End) {
		return
	}
	if next != "" {
		if s.seen[next] {
			return
		}
		s.seen[next] = true
	}
	s.add(rows)
	s.expected.Cursor = next
	s.complete = next == ""
}

func (s Snapshot) Expected() Receipt { return s.expected }
func (s Snapshot) Rows() []Row       { return append([]Row(nil), s.rows...) }
func (s Snapshot) Complete() bool    { return s.complete }
