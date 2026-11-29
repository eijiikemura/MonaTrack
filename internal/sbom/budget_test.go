// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"strings"
	"testing"
)

func TestSPDXPackageAndDepthBudgets(t *testing.T) {
	many := `{"spdxVersion":"SPDX-2.3","packages":[` + strings.Repeat(`{},`, 5000) + `{}]}`
	if _, e := ReadSPDX(strings.NewReader(many)); e == nil {
		t.Fatal("package budget not enforced")
	}
	deep := `{"x":` + strings.Repeat(`[`, 65) + `0` + strings.Repeat(`]`, 65) + `}`
	if e := inspectJSON([]byte(deep)); e == nil {
		t.Fatal("depth budget not enforced")
	}
}
