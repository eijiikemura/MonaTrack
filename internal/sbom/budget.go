// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// Bound allocation amplification before the upstream SPDX object decoder.
func inspectJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	depth, nodes := 0, 0
	for {
		token, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return errors.New("invalid JSON")
		}
		nodes++
		if nodes > 1000000 {
			return errors.New("SBOM node budget exceeded")
		}
		switch v := token.(type) {
		case json.Delim:
			if v == '{' || v == '[' {
				depth++
			} else {
				depth--
			}
			if depth > 64 {
				return errors.New("SBOM nesting budget exceeded")
			}
		case string:
			if len(v) > 65536 {
				return errors.New("SBOM string budget exceeded")
			}
		}
	}
	var head struct {
		Packages []json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(data, &head) != nil || len(head.Packages) > 5000 {
		return errors.New("SBOM package budget exceeded")
	}
	return nil
}
