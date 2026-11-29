// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"os"
	"strings"
	"testing"
)

func TestReadSample(t *testing.T) {
	f, err := os.Open("../../sample.spdx.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ps, err := ReadSPDX(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0].QueryName != "lodash" || ps[0].Ecosystem != "npm" || ps[0].Version != "4.17.20" || ps[0].SkipReason != "" || ps[1].SkipReason == "" {
		t.Fatalf("unexpected packages: %+v", ps)
	}
}
func TestReadRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{`null`, `{}`, `{"spdxVersion":"SPDX-2.2"}`, `{"spdxVersion":"SPDX-2.3","packages":[null]}`, `{"spdxVersion":"SPDX-2.3","packages":"invalid"}`, `{"spdxVersion":"SPDX-2.3"} {}`} {
		t.Run(input, func(t *testing.T) {
			if _, err := ReadSPDX(strings.NewReader(input)); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
	if _, err := ReadSPDX(strings.NewReader(strings.Repeat(" ", MaxSize+1))); err == nil {
		t.Fatal("oversized SBOM accepted")
	}
}
func TestNormalize(t *testing.T) {
	cases := []struct {
		raw, version, ecosystem, name, wantVersion string
		skip                                       bool
	}{
		{"pkg:npm/%40scope/name@1.2.3", "", "npm", "@scope/name", "1.2.3", false},
		{"pkg:maven/org.example/lib@1.0", "", "Maven", "org.example:lib", "1.0", false},
		{"pkg:golang/github.com/example/lib@v1.0.0", "", "Go", "github.com/example/lib", "v1.0.0", false},
		{"pkg:pypi/django", "1.0", "PyPI", "django", "1.0", false},
		{"pkg:nuget/Example@1.0", "", "NuGet", "Example", "1.0", false},
		{"pkg:cargo/example@1.0", "", "crates.io", "example", "1.0", false},
		{"pkg:gem/example@1.0", "", "RubyGems", "example", "1.0", false},
		{"pkg:npm/example@1", "2", "", "", "", true},
		{"pkg:npm/example", "", "", "", "", true},
		{"pkg:generic/example@1", "", "", "", "", true},
		{"pkg:deb/debian/curl@1?distro=debian-12", "", "", "", "", true},
		{"pkg:npm/example@1?download_url=https%3A%2F%2Fexample.org", "", "", "", "", true},
		{"pkg:npm/example@1#src", "", "", "", "", true},
		{"pkg:pypi/unexpected/name@1", "", "", "", "", true},
		{"not a purl", "", "", "", "", true},
	}
	for _, tt := range cases {
		t.Run(tt.raw, func(t *testing.T) {
			p := Package{Version: tt.version}
			normalize(&p, tt.raw)
			if (p.SkipReason != "") != tt.skip {
				t.Fatalf("skip: %+v", p)
			}
			if !tt.skip && (p.Ecosystem != tt.ecosystem || p.QueryName != tt.name || p.Version != tt.wantVersion) {
				t.Fatalf("unexpected: %+v", p)
			}
		})
	}
}
func TestAmbiguousPURLs(t *testing.T) {
	input := `{"spdxVersion":"SPDX-2.3","packages":[{"name":"x","externalRefs":[{"referenceType":"purl","referenceLocator":"pkg:npm/x@1"},{"referenceType":"purl","referenceLocator":"pkg:npm/y@1"}]}]}`
	ps, err := ReadSPDX(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if ps[0].SkipReason == "" {
		t.Fatal("ambiguous identity accepted")
	}
}

func TestNpmSourceQualifier(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		skip bool
	}{
		{"pkg:npm/lodash@4.17.20?source=PUBLIC_REGISTRY", false},
		{"pkg:npm/lodash@4.17.20?source=OTHER", true},
		{"pkg:npm/lodash@4.17.20?source=LOCAL", true},
		{"pkg:npm/lodash@4.17.20?source=PUBLIC_REGISTRY&repository_url=https://example.org", true},
	} {
		p := Package{}
		normalize(&p, tt.raw)
		if (p.SkipReason != "") != tt.skip {
			t.Fatalf("%s: %+v", tt.raw, p)
		}
	}
}
