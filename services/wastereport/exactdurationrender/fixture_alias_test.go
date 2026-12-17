package exactdurationrender

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type fixtureID struct{ repo, run, attempt, job string }

type fixtureRow struct {
	id    fixtureID
	ns    *int64
	class string
}

type fixtureMember struct {
	Alias string  `json:"alias"`
	NS    *string `json:"duration_ns"`
	Class string  `json:"retry_class"`
}

var opaqueAlias = regexp.MustCompile(`^[A-Z][0-9]{2}$`)

// renderAliasFixture opts into the private, partial, unpriced fixture.
// Only the caller binds identities. Neither output receives the roster.
func renderAliasFixture(rows []fixtureRow, aliases map[fixtureID]string) (Views, error) {
	if len(rows) != len(aliases) {
		return Views{}, errors.New("fixture roster mismatch")
	}
	p := Projection{Jobs: make([]Job, len(rows))}
	members := make([]fixtureMember, len(rows))
	seen := make(map[string]bool)
	var total int64
	var fractional bool
	for i, row := range rows {
		a := aliases[row.id]
		if !opaqueAlias.MatchString(a) || seen[a] {
			return Views{}, errors.New("missing or repeated fixture alias")
		}
		seen[a] = true
		switch row.class {
		case "first", "retry", "unknown":
		default:
			return Views{}, errors.New("invalid fixture class")
		}
		members[i] = fixtureMember{Alias: a, Class: row.class}
		if row.ns != nil {
			n := *row.ns
			if n < 0 || n > math.MaxInt64-total {
				return Views{}, errors.New("invalid fixture duration")
			}
			total += n
			fractional = fractional || n%1e9 != 0
			value := strconv.FormatInt(n, 10)
			members[i].NS = &value
			// Render supplies the ordinary report and coverage. Preserve
			// remainders for its partial observed field below.
			seconds := n / 1e9
			p.Jobs[i].Seconds = &seconds
		}
	}

	v, err := Render(p)
	if err != nil {
		return Views{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(v.JSON), &fields); err != nil {
		return Views{}, err
	}
	if fractional {
		exact := strconv.FormatInt(total/1e9, 10)
		if rem := total % 1e9; rem != 0 {
			exact += strings.TrimRight(fmt.Sprintf(".%09d", rem), "0")
		}
		old := "Observed seconds: " + string(fields["observed_seconds"]) + "\n"
		v.Text = strings.Replace(v.Text, old, "Observed seconds: "+exact+"\n", 1)
		fields["observed_seconds"] = json.RawMessage(exact)
	}

	var block strings.Builder
	block.WriteString("Fixture-only membership (alias duration_ns retry_class):\n")
	for _, m := range members {
		value := "unknown"
		if m.NS != nil {
			value = *m.NS
		}
		fmt.Fprintf(&block, "%s %s %s\n", m.Alias, value, m.Class)
	}
	fields["fixture_only_membership"], err = json.Marshal(members)
	if err != nil {
		return Views{}, err
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return Views{}, err
	}
	return Views{Text: v.Text + block.String(), JSON: string(data) + "\n"}, nil
}
