package wasteoverlap

import "errors"

// WallDelta reports observed occupied time beyond the independent job wall.
// OverrunMS is nil when either measurement is missing. With unassigned
// attempts the observed overrun is only a lower bound.
type WallDelta struct {
	OverrunMS  *int64
	Unassigned int
}

// ExactWallDelta compares a single job's interval union with its wall duration.
func ExactWallDelta(tests []Interval, jobWallMS *int64) (WallDelta, error) {
	if jobWallMS != nil && *jobWallMS < 0 {
		return WallDelta{}, errors.New("negative job wall duration")
	}
	occupied, err := ExactOccupancy(tests)
	if err != nil {
		return WallDelta{}, err
	}
	result := WallDelta{Unassigned: occupied.Unassigned}
	if occupied.OccupiedMS != nil && jobWallMS != nil {
		overrun := max(0, *occupied.OccupiedMS-*jobWallMS)
		result.OverrunMS = &overrun
	}
	return result, nil
}
