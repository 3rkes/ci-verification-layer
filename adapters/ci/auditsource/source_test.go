package auditsource

import "testing"

func TestSourceScopeRejection(t *testing.T) {
	scope := Scope{RepositoryID: 71, FullName: "fixture-org/synthetic", StartUTC: "2026-11-01T00:00:00Z", EndUTC: "2026-12-01T00:00:00Z"}
	fixture := Fixture{
		Scope:  Scope{RepositoryID: 71, FullName: "fixture-org/synthetic", StartUTC: "2026-11-01T00:00:00Z", EndUTC: "2026-12-01T00:00:00Z"},
		Method: "GET", Path: "/repos/fixture-org/synthetic/actions/runs", Anonymous: true, Public: true, Status: 200,
	}
	t.Run("exact match", func(t *testing.T) {
		got, err := ValidateSource(scope, fixture)
		want := Receipt{Scope: scope, Method: "GET", Path: fixture.Path}
		if err != nil || got != want {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
	})
	for name, change := range map[string]func(*Fixture){
		"anonymous denial":       func(f *Fixture) { f.Status = 403 },
		"redirect":               func(f *Fixture) { f.Status = 302 },
		"followed redirect":      func(f *Fixture) { f.Redirected = true },
		"authenticated":          func(f *Fixture) { f.Anonymous = false },
		"private":                func(f *Fixture) { f.Public = false },
		"reused name":            func(f *Fixture) { f.Scope.RepositoryID++ },
		"renamed repository":     func(f *Fixture) { f.Scope.FullName = "fixture-org/other" },
		"other route repository": func(f *Fixture) { f.Path = "/repos/fixture-org/other/actions/runs" },
		"write":                  func(f *Fixture) { f.Method = "POST" },
		"query":                  func(f *Fixture) { f.Path += "?page=2" },
		"logs":                   func(f *Fixture) { f.Path += "/42/logs" },
		"shifted interval":       func(f *Fixture) { f.Scope.StartUTC = "2026-11-02T00:00:00Z" },
	} {
		t.Run(name, func(t *testing.T) { f := fixture; change(&f); reject(t, scope, f) })
	}
	// Matching invalid inputs must fail independently of the equality check.
	for name, change := range map[string]func(*Scope){
		"missing ID":            func(s *Scope) { s.RepositoryID = 0 },
		"dot segment":           func(s *Scope) { s.FullName = "fixture-org/.." },
		"multiple repositories": func(s *Scope) { s.FullName = "fixture-org/a,b" },
		"missing start":         func(s *Scope) { s.StartUTC = "" },
		"missing zone":          func(s *Scope) { s.EndUTC = "2026-12-01T00:00:00" },
		"offset":                func(s *Scope) { s.StartUTC = "2026-11-01T00:00:00+00:00" },
		"fraction":              func(s *Scope) { s.StartUTC = "2026-11-01T00:00:00.000Z" },
		"empty":                 func(s *Scope) { s.EndUTC = s.StartUTC },
		"reversed":              func(s *Scope) { s.StartUTC, s.EndUTC = s.EndUTC, s.StartUTC },
	} {
		t.Run(name, func(t *testing.T) {
			f := fixture
			change(&f.Scope)
			f.Path = "/repos/" + f.Scope.FullName + "/actions/runs"
			reject(t, f.Scope, f)
		})
	}
}

func reject(t *testing.T, s Scope, f Fixture) {
	t.Helper()
	if got, err := ValidateSource(s, f); err == nil || got != (Receipt{}) {
		t.Fatalf("expected zero receipt and error, got %+v, %v", got, err)
	}
}
