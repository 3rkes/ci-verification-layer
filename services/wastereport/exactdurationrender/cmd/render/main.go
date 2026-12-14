package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	renderer "github.com/3rkes/ci-verification-layer/services/wastereport/exactdurationrender"
)

func run(args []string) error {
	if (len(args) != 2 && len(args) != 5) || (args[1] != "text" && args[1] != "json") {
		return errors.New("usage: render PROJECTION.json text|json [EXPECTED_REPO START_INCLUSIVE_UTC END_EXCLUSIVE_UTC]")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return errors.New("cannot read projection")
	}
	var p renderer.Projection
	if err = json.Unmarshal(data, &p); err != nil {
		return errors.New("invalid projection")
	}
	var expected renderer.Scope
	if len(args) == 5 {
		expected = renderer.Scope{Repo: args[2], Window: args[3:5]}
	}
	views, err := renderer.RenderScoped(p, expected)
	if err != nil {
		return err
	}
	output := views.Text
	if args[1] == "json" {
		output = views.JSON
	}
	_, err = fmt.Print(output)
	return err
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
