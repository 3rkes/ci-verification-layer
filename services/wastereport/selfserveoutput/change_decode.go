package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Inspect decoded member names before encoding/json can overwrite an amount.
func (c *change) UnmarshalJSON(data []byte) error {
	type plain change
	dec := json.NewDecoder(bytes.NewReader(data))
	first, err := dec.Token()
	if err != nil {
		return err
	}
	if first == json.Delim('{') {
		var minutes, rate bool
		for dec.More() {
			token, err := dec.Token()
			if err != nil {
				return err
			}
			key := token.(string)
			switch {
			case strings.EqualFold(key, "ci_minutes"):
				if minutes {
					return fmt.Errorf("duplicate ci_minutes")
				}
				minutes = true
			case strings.EqualFold(key, "rate_cents"):
				if rate {
					return fmt.Errorf("duplicate rate_cents")
				}
				rate = true
			}
			// Consume one whole value so nested keys stay local to that value.
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return err
			}
		}
	}
	return json.Unmarshal(data, (*plain)(c))
}
