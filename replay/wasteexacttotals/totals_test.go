package wasteexacttotals_test

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	command = "services/wastereport/selfserveoutput"
	fixture = "dashboard/testdata/waste-report/cases.json"
)

type change struct{ minutes, rate int }
type totals struct{ observed, priced, cents string }

func (want totals) check(got totals) error {
	if got != want {
		return fmt.Errorf("got %+v, exact %+v", got, want)
	}
	return nil
}

func TestSyntheticExactTotals(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", command)
	build.Env = append(build.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	stock, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}

	const max = 1<<(strconv.IntSize-1) - 1
	const quarter = 1 << (strconv.IntSize - 2)
	min := strconv.Itoa(-max - 1)
	for _, tc := range []struct {
		name string
		rows [2]change
		// Only the specific known wrap is eligible for a detection-only result.
		wrap *totals
	}{
		{"boundary", [2]change{{max - 1, 1}, {1, 1}}, nil},
		{"observed_sum", [2]change{{max, 0}, {1, 1}}, &totals{min, min, "1"}},
		{"single_product", [2]change{{quarter + 1, 4}, {0, 1}}, &totals{strconv.Itoa(quarter + 1), strconv.Itoa(quarter + 1), "4"}},
		{"product_sum", [2]change{{quarter, 1}, {quarter / 2, 2}}, &totals{strconv.Itoa(quarter + quarter/2), strconv.Itoa(quarter + quarter/2), min}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := layout(t, stock, tc.rows)
			var minutes, cents big.Int
			for _, row := range tc.rows {
				m := big.NewInt(int64(row.minutes))
				minutes.Add(&minutes, m)
				cents.Add(&cents, new(big.Int).Mul(m, big.NewInt(int64(row.rate))))
			}
			want := totals{minutes.String(), minutes.String(), cents.String()}
			overflow := minutes.BitLen() >= strconv.IntSize || cents.BitLen() >= strconv.IntSize
			if overflow != (tc.wrap != nil) {
				t.Fatal("incorrect overflow fixture")
			}
			// Keep testing rejection even when the renderer starts refusing or
			// returning arbitrary-precision totals.
			if overflow && want.check(*tc.wrap) == nil {
				t.Fatal("oracle accepted wrapped totals")
			}
			for _, format := range []string{"text", "json"} {
				t.Run(format, func(t *testing.T) {
					cmd := exec.Command(binary, "--case", "complete", "--include-model", "--format", format)
					cmd.Dir = dir
					out, err := cmd.Output()
					if err != nil {
						if exit, ok := err.(*exec.ExitError); overflow && ok && exit.ExitCode() > 0 && len(out) == 0 {
							return
						}
						t.Fatalf("unexpected failure: %v, stdout=%q", err, out)
					}
					var got totals
					if format == "text" {
						got = readText(t, string(out))
					} else {
						got = readJSON(t, out)
					}
					mismatch := want.check(got)
					if mismatch == nil {
						return
					}
					// A passing detector does not establish report correctness. Keep this
					// diagnostic narrow so new discrepancies fail and a fix passes directly.
					if overflow && got == *tc.wrap {
						t.Logf("REJECTED wrapped report: %v", mismatch)
						return
					}
					t.Fatal(mismatch)
				})
			}
		})
	}
}

func layout(t *testing.T, stock []byte, rows [2]change) string {
	t.Helper()
	var cases map[string]json.RawMessage
	if err := json.Unmarshal(stock, &cases); err != nil {
		t.Fatal(err)
	}
	var complete map[string]json.RawMessage
	if err := json.Unmarshal(cases["complete"], &complete); err != nil {
		t.Fatal(err)
	}
	var changes []map[string]json.RawMessage
	if err := json.Unmarshal(complete["changes"], &changes); err != nil {
		t.Fatal(err)
	}
	if len(changes) != len(rows) {
		t.Fatal("expected two complete changes")
	}
	for i, row := range rows {
		fields := changes[i]
		fields["ci_minutes"] = json.RawMessage(strconv.Itoa(row.minutes))
		fields["rate_cents"] = json.RawMessage(strconv.Itoa(row.rate))
	}
	var err error
	complete["changes"], err = json.Marshal(changes)
	if err != nil {
		t.Fatal(err)
	}
	cases["complete"], err = json.Marshal(complete)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir, path := filepath.Join(root, command), filepath.Join(root, fixture)
	for _, d := range []string{dir, filepath.Dir(path)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readText(t *testing.T, out string) totals {
	t.Helper()
	field := func(label string) string {
		var values []string
		for _, line := range strings.Split(out, "\n") {
			if value, ok := strings.CutPrefix(line, label+": "); ok {
				values = append(values, value)
			}
		}
		if len(values) != 1 {
			t.Fatalf("%s: expected one value, got %q", label, values)
		}
		return values[0]
	}
	return totals{field("Observed job minutes"), field("Priced job minutes"), field("Modeled cost (USD cents)")}
}

func readJSON(t *testing.T, out []byte) totals {
	t.Helper()
	var report struct {
		Observed json.RawMessage `json:"observed_job_minutes"`
		Model    struct {
			Priced json.RawMessage `json:"priced_job_minutes"`
			Cents  json.RawMessage `json:"cost_cents"`
		} `json:"model_estimate"`
	}
	if err := json.Unmarshal(out, &report); err != nil {
		t.Fatal(err)
	}
	return totals{string(report.Observed), string(report.Model.Priced), string(report.Model.Cents)}
}
