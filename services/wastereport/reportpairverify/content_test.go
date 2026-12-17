package reportpairverify

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportFiles(t *testing.T) {
	const text = "Résumé\n"
	const json = "{\"x\":\"\\u00e9\"}\n"
	check := func(t *testing.T, originalText, originalJSON, actualText, actualJSON string, want bool) {
		t.Helper()
		dir := t.TempDir()
		open := func(role, original, actual string) Artifact {
			t.Helper()
			a := artifact(role, original)
			path := filepath.Join(dir, role)
			writeReport(t, path, actual)
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { f.Close() })
			a.Reader = f
			return a
		}
		a := open("text", originalText, actualText)
		b := open("json", originalJSON, actualJSON)
		if got := Verify("A", 64, a, b); got != want {
			t.Errorf("Verify = %v, want %v", got, want)
		}
		if got := Reopen("A", 64, filepath.Join(dir, "text"), filepath.Join(dir, "json"), a.Receipt, b.Receipt); got != want {
			t.Errorf("Reopen = %v, want %v", got, want)
		}
	}
	check(t, text, json, text, json, true)
	check(t, "", "", "", "", false)
	check(t, text, json, "Résumé ", json, false)
	check(t, text, json, text, strings.ReplaceAll(json, "\n", "\t"), false)
	for name, bad := range map[string]string{
		"empty":     "",
		"blank":     " \t\r\n",
		"internal":  "a\xffb",
		"truncated": "a\xe2\x82",
	} {
		t.Run(name, func(t *testing.T) {
			check(t, bad, json, bad, json, false)
			check(t, text, bad, text, bad, false)
		})
	}
}

func TestReportReadBoundaries(t *testing.T) {
	// The first byte of the final rune lands at the end of the first buffer.
	prefix := strings.Repeat(" ", 8191)
	valid := prefix + "🌍"
	limit := int64(len(valid))
	escaped := strings.Repeat(" ", len(valid)-8) + "\"\\u00e9\""
	for _, tc := range []struct {
		name string
		body string
		end  error
		want bool
	}{
		{"complete", valid, io.EOF, true},
		{"replacement", prefix + "\ufffd", io.EOF, true},
		{"malformed", "x" + prefix[1:] + "\xf0\x9f!x", io.EOF, false},
		{"truncated", "x" + prefix[1:] + "\xf0\x9f\x8c", io.EOF, false},
		{"extra", valid + " ", io.EOF, false},
		{"failure", valid, io.ErrUnexpectedEOF, false},
	} {
		for mode, chunk := range map[string]int{"single": 1, "buffer": 8192} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				stream := func(role, body string, end error) Artifact {
					a := artifact(role, body)
					a.Reader = readFunc(func(p []byte) (int, error) {
						n := copy(p[:min(len(p), chunk)], body)
						body = body[n:]
						if len(body) == 0 {
							return n, end
						}
						return n, nil
					})
					return a
				}
				a := stream("text", tc.body, tc.end)
				b := stream("json", escaped, io.EOF)
				if got := Verify("A", limit, a, b); got != tc.want {
					t.Fatalf("Verify = %v, want %v", got, tc.want)
				}
			})
		}
	}
}
