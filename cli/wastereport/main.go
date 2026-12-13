package main

import (
	"bytes"
	"io"
	"os"
	"time"
)

const usage = "Usage: wastereport --fixture < snapshot.txt\n"

type evidence string

const (
	complete    evidence = "complete"
	partial     evidence = "partial"
	unavailable evidence = "unavailable"
)

// Each byte declares the source coverage of one synthetic day.
func snapshot(r io.Reader) evidence {
	const prefix = "synthetic-actions-v1 "
	const size = len(prefix) + 30 + 1
	data, err := io.ReadAll(io.LimitReader(r, int64(size+1)))
	if err != nil || len(data) != size || !bytes.HasPrefix(data, []byte(prefix)) || data[size-1] != '\n' {
		return unavailable
	}
	known := false
	full := true
	for _, day := range data[len(prefix) : size-1] {
		switch day {
		case 'C':
			known = true
		case 'P':
			known = true
			full = false
		case '?':
			full = false
		default:
			return unavailable
		}
	}
	if full {
		return complete
	}
	if known {
		return partial
	}
	return unavailable
}

func run(args []string, source io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		if _, err := io.WriteString(stdout, usage); err != nil {
			return 1
		}
		return 0
	}
	if len(args) != 1 || args[0] != "--fixture" {
		io.WriteString(stderr, usage)
		return 2
	}
	state := snapshot(source)
	code := 1
	switch state {
	case complete:
		code = 0
	case partial:
	default:
		state = unavailable
	}
	if _, err := io.WriteString(stdout, "synthetic evidence: "+string(state)+"\n"); err != nil {
		return 1
	}
	return code
}

func main() {
	deadline := time.NewTimer(3 * time.Second)
	done := make(chan int, 1)
	go func() {
		done <- run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	}()
	select {
	case code := <-done:
		os.Exit(code)
	case <-deadline.C:
		// A blocked input or output stream must not delay exit.
		os.Exit(124)
	}
}
