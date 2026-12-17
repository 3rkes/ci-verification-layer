package reportpairverify

import (
	"io"
	"os"
)

// Reopen verifies two distinct regular files at trusted local paths
// against their original receipts. It returns true only after both files close successfully.
func Reopen(current string, maxBytes int64, textPath, jsonPath string, textReceipt, jsonReceipt *Receipt) bool {
	return reopen(current, maxBytes, textPath, jsonPath, textReceipt, jsonReceipt,
		func(path string) (reportFile, error) { return os.Open(path) })
}

type reportFile interface {
	io.ReadCloser
	Stat() (os.FileInfo, error)
}

func reopen(current string, maxBytes int64, textPath, jsonPath string, textReceipt, jsonReceipt *Receipt,
	open func(string) (reportFile, error)) (ok bool) {
	text, err := open(textPath)
	if err != nil {
		return false
	}
	defer func() {
		if text.Close() != nil {
			ok = false
		}
	}()

	json, err := open(jsonPath)
	if err != nil {
		return false
	}
	defer func() {
		if json.Close() != nil {
			ok = false
		}
	}()

	// Compare the handles we actually read, including hard-link aliases.
	a, err := text.Stat()
	if err != nil || a == nil || !a.Mode().IsRegular() {
		return false
	}
	b, err := json.Stat()
	if err != nil || b == nil || !b.Mode().IsRegular() || os.SameFile(a, b) {
		return false
	}
	return Verify(current, maxBytes,
		Artifact{Reader: text, Receipt: textReceipt},
		Artifact{Reader: json, Receipt: jsonReceipt})
}
