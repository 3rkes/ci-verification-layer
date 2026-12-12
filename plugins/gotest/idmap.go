package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"syscall"
	"unicode/utf8"
)

var approvedID = regexp.MustCompile(`^civ_[0-9a-f]{32}$`)

// Parse exact field names and reject repeated keys, including escaped aliases.
func fields(data []byte, size int) map[string]json.RawMessage {
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil
	}
	values := make(map[string]json.RawMessage, size)
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || values[name] != nil || len(values) >= size {
			return nil
		}
		var raw json.RawMessage
		if d.Decode(&raw) != nil {
			return nil
		}
		values[name] = raw
	}
	if _, err = d.Token(); err != nil || len(values) != size {
		return nil
	}
	if _, err = d.Token(); err != io.EOF {
		return nil
	}
	return values
}

func stringField(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

func loadIDs(path string, meta identity) map[string]string {
	const limit = 4 << 20
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit || !utf8.Valid(data) {
		return nil
	}
	m := fields(data, 5)
	if stringField(m["version"]) != "civ-local-test-id-map.v1" || stringField(m["repo"]) != meta.Repo || stringField(m["head_sha"]) != meta.Head || stringField(m["runner"]) != "go" {
		return nil
	}
	var entries []json.RawMessage
	if json.Unmarshal(m["entries"], &entries) != nil || len(entries) == 0 {
		return nil
	}
	ids := make(map[string]string, len(entries))
	used := make(map[string]bool, len(entries))
	for _, entry := range entries {
		pair := fields(entry, 2)
		native, wire := stringField(pair["native_id"]), stringField(pair["test_id"])
		// encoding/json substitutes U+FFFD for unpaired surrogate escapes. Reject
		// that character rather than match a native identity through substitution.
		if native == "" || bytes.ContainsRune([]byte(native), '\uFFFD') || !approvedID.MatchString(wire) || ids[native] != "" || used[wire] {
			return nil
		}
		ids[native] = wire
		used[wire] = true
	}
	return ids
}
