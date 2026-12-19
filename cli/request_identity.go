package main

import (
	"encoding/json"
	"errors"
	"strings"
)

func (q request) MarshalJSON() ([]byte, error) {
	owner, name, _ := strings.Cut(q.Repo, "/")
	if owner == "." || owner == ".." || name == "." || name == ".." {
		return nil, errors.New("invalid repository component")
	}
	// Git uses the null object ID for a missing revision.
	if strings.TrimLeft(q.Base, "0") == "" || strings.TrimLeft(q.Head, "0") == "" {
		return nil, errors.New("missing commit ID")
	}
	type wireRequest request
	return json.Marshal(wireRequest(q))
}
