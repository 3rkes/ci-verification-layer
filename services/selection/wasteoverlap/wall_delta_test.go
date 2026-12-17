package wasteoverlap

import (
	"reflect"
	"testing"
)

func TestExactWallDelta(t *testing.T) {
	const high = 1 << 53
	span := func(a, b int64) Interval { return Interval{StartMS: ms(a), EndMS: ms(b)} }
	overlap := []Interval{span(0, 8), span(4, 12)}
	for _, tc := range []struct {
		name string
		rows []Interval
		wall *int64
		want WallDelta
	}{
		{"overlap", overlap, ms(10), WallDelta{ms(2), 0}},
		{"equal", overlap, ms(12), WallDelta{ms(0), 0}},
		{"below", overlap, ms(13), WallDelta{ms(0), 0}},
		{"measured_empty", []Interval{span(7, 7)}, ms(0), WallDelta{ms(0), 0}},
		{"absent_wall", overlap, nil, WallDelta{}},
		{"no_rows", nil, ms(1), WallDelta{}},
		{"incomplete", []Interval{{StartMS: ms(1)}, {}}, ms(1), WallDelta{nil, 2}},
		{"partial", []Interval{span(0, 8), {EndMS: ms(10)}}, ms(5), WallDelta{ms(3), 1}},
		{"one_ms_above_2pow53", []Interval{span(0, high+1)}, ms(high), WallDelta{ms(1), 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExactWallDelta(tc.rows, tc.wall)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, error %v, want %+v", got, err, tc.want)
			}
		})
	}
}

func TestExactWallDeltaRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  Interval
		wall *int64
	}{
		{"negative_wall", Interval{}, ms(-1)},
		{"reversed", Interval{ms(4), ms(2)}, ms(1)},
		{"negative_without_wall", Interval{StartMS: ms(-1)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExactWallDelta([]Interval{{}, {ms(0), ms(5)}, tc.row}, tc.wall)
			if err == nil || got != (WallDelta{}) {
				t.Fatalf("got %+v, error %v, want empty result and error", got, err)
			}
		})
	}
}
