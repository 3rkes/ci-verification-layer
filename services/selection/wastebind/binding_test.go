package wastebind

import "testing"

// All records are local synthetic fixtures. The caller supplies the expected
// key independently of both evidence sets. Test IDs are compared byte for byte.
type key struct {
	repo, tree, run, test string
	attempt               int
}

type change struct {
	key
	paths []string
}

type observation struct {
	key
	durationMS *int
}

type attribution struct {
	paths      []string
	durationMS *int
	assigned   bool
}

func bind(expected key, changes []change, observations []observation) attribution {
	if expected.repo == "" || expected.tree == "" || expected.run == "" || expected.test == "" || expected.attempt < 1 {
		return attribution{}
	}
	var matches []change
	for _, row := range changes {
		if row.key == expected {
			matches = append(matches, row)
		}
	}
	if len(matches) != 1 || len(matches[0].paths) == 0 {
		return attribution{}
	}
	for _, path := range matches[0].paths {
		if path == "" {
			return attribution{}
		}
	}
	var observed []observation
	for _, row := range observations {
		if row.key == expected {
			observed = append(observed, row)
		}
	}
	if len(observed) != 1 || observed[0].durationMS == nil || *observed[0].durationMS < 0 {
		return attribution{}
	}
	return attribution{matches[0].paths, observed[0].durationMS, true}
}

func TestBind(t *testing.T) {
	expected := key{"fixture/repo", "fixture-tree-A", "fixture-run", "opaque::ID[01]", 2}
	duration := 17
	changes := []change{{expected, []string{"fake/component.go"}}}
	rows := []observation{{expected, &duration}}
	for _, ms := range []int{17, 0} {
		duration = ms
		got := bind(expected, changes, rows)
		if !got.assigned || got.durationMS == nil || *got.durationMS != ms || len(got.paths) != 1 || got.paths[0] != "fake/component.go" {
			t.Fatalf("exact match (%d ms): %+v", ms, got)
		}
	}
	unassigned := func(t *testing.T, c []change, o []observation) {
		t.Helper()
		if got := bind(expected, c, o); got.assigned || got.paths != nil || got.durationMS != nil {
			t.Fatalf("unexpected attribution: %+v", got)
		}
	}
	for name, alter := range map[string]func(*key){
		"repository": func(k *key) { k.repo = "fixture/other" },
		"tree":       func(k *key) { k.tree = "fixture-tree-old" },
		"run":        func(k *key) { k.run = "fixture-run-old" },
		"attempt":    func(k *key) { k.attempt-- },
		"test":       func(k *key) { k.test = "opaque::id[01]" },
	} {
		t.Run(name, func(t *testing.T) {
			wrong := expected
			alter(&wrong)
			c := []change{{wrong, changes[0].paths}}
			o := []observation{{wrong, &duration}}
			unassigned(t, c, rows)
			unassigned(t, changes, o)
			unassigned(t, c, o)
		})
	}
	unassigned(t, nil, rows)
	unassigned(t, changes, nil)
	unassigned(t, []change{{expected, nil}}, rows)
	unassigned(t, changes, []observation{{expected, nil}})
	unassigned(t, append(changes, changes[0]), rows)
	unassigned(t, changes, append(rows, rows[0]))
}
