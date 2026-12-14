//go:build linux

package wastefilefixture

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// publish is a fixture-only entry point. The caller owns the private directory.
func publish(ctx context.Context, dir string, render func(io.Writer) error) (err error) {
	stage, err := os.CreateTemp(dir, ".report-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(stage.Name()))
		}
	}()

	err = errors.Join(render(stage), stage.Close())
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(stage.Name(), filepath.Join(dir, "report"))
}

func TestSyntheticPublication(t *testing.T) {
	const previous = "synthetic previous complete report\n"
	const prefix = "synthetic minutes=unknown\n"
	const suffix = "synthetic misses=0\n"
	writeFailure := errors.New("synthetic write failure")

	for _, initial := range []string{"existing", "absent"} {
		for _, outcome := range []string{"success", "cancel", "write-error"} {
			t.Run(initial+"/"+outcome, func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "report")
				if initial == "existing" {
					if err := os.WriteFile(path, []byte(previous), 0600); err != nil {
						t.Fatal(err)
					}
				}
				checkOutput := func(exists bool, want string) {
					t.Helper()
					got, err := os.ReadFile(path)
					if !exists && errors.Is(err, os.ErrNotExist) {
						return
					}
					if !exists || err != nil || string(got) != want {
						t.Fatalf("output exists=%v, want %q, got %q (read error %v)", exists, want, got, err)
					}
				}

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				err := publish(ctx, dir, func(w io.Writer) error {
					if _, err := io.WriteString(w, prefix); err != nil {
						return err
					}
					checkOutput(initial == "existing", previous)
					if outcome == "write-error" {
						return writeFailure
					}
					if outcome == "cancel" {
						cancel()
						return nil
					}
					_, err := io.WriteString(w, suffix)
					return err
				})
				var wantErr error
				switch outcome {
				case "cancel":
					wantErr = context.Canceled
				case "write-error":
					wantErr = writeFailure
				}
				if !errors.Is(err, wantErr) {
					t.Fatalf("publish returned %v, want %v", err, wantErr)
				}
				if outcome == "success" {
					checkOutput(true, prefix+suffix)
				} else {
					checkOutput(initial == "existing", previous)
				}

				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if entry.Name() != "report" {
						t.Fatalf("unexpected staged output %q", entry.Name())
					}
				}
			})
		}
	}
}
