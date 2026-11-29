// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	purl "github.com/package-url/packageurl-go"
	spdxjson "github.com/spdx/tools-golang/json"
	spdx "github.com/spdx/tools-golang/spdx/v2/v2_3"
)

const MaxSize = 16 << 20

type Package struct {
	InstalledVersion string `json:"installedVersion,omitempty"`
	ID               string
	Name             string
	Version          string
	Ecosystem        string
	QueryName        string
	SkipReason       string
}

// ReadSPDX imports SPDX 2.3; it is intentionally not a full schema validator.
func ReadSPDX(r io.Reader) ([]Package, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read SBOM: %w", err)
	}
	if len(data) > MaxSize {
		return nil, fmt.Errorf("SBOM exceeds 16 MiB")
	}
	if err := inspectJSON(data); err != nil {
		return nil, err
	}
	var header struct {
		Version string `json:"spdxVersion"`
	}
	if json.Unmarshal(data, &header) != nil || header.Version != "SPDX-2.3" {
		return nil, fmt.Errorf("expected SPDX-2.3 JSON document")
	}
	var doc spdx.Document
	if err := readDocument(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid SPDX document")
	}
	result := make([]Package, 0, len(doc.Packages))
	for _, pkg := range doc.Packages {
		if pkg == nil {
			return nil, fmt.Errorf("null package in SPDX document")
		}
		p := Package{ID: string(pkg.PackageSPDXIdentifier), Name: pkg.PackageName, Version: pkg.PackageVersion}
		var refs []string
		for _, ref := range pkg.PackageExternalReferences {
			if ref != nil && ref.RefType == "purl" {
				refs = append(refs, ref.Locator)
			}
		}
		switch {
		case strings.TrimSpace(p.Name) == "":
			p.SkipReason = "missing package name"
		case len(refs) == 0:
			p.SkipReason = "missing purl; ecosystem cannot be inferred"
		case len(refs) > 1:
			p.SkipReason = "multiple purls are ambiguous"
		default:
			normalize(&p, refs[0])
		}
		result = append(result, p)
	}
	return result, nil
}

// The upstream decoder can panic on malformed nested nodes (e.g. null packages).
// Contain those panics at the untrusted document boundary, without echoing input.
func readDocument(data []byte, doc *spdx.Document) (err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("invalid SPDX document structure")
		}
	}()
	return spdxjson.ReadInto(bytes.NewReader(data), doc)
}

func normalize(p *Package, raw string) {
	u, err := purl.FromString(raw)
	if err != nil {
		p.SkipReason = "invalid purl"
		return
	}
	if u.Type == "deb" || u.Type == "apk" || u.Type == "rpm" {
		normalizeOS(p, u)
		return
	}
	ecosystems := map[string]string{"npm": "npm", "pypi": "PyPI", "golang": "Go", "maven": "Maven", "nuget": "NuGet", "cargo": "crates.io", "gem": "RubyGems"}
	p.Ecosystem = ecosystems[u.Type]
	if p.Ecosystem == "" {
		p.SkipReason = "unsupported purl ecosystem"
		return
	}
	if u.Subpath != "" {
		p.SkipReason = "purl subpath is not supported"
		return
	}
	for _, q := range u.Qualifiers {
		// SCALIBR explicitly identifies public npm registry packages this way.
		// Do not discard private/local/unknown source qualifiers and query them
		// as if they were public registry packages.
		if u.Type != "npm" || q.Key != "source" || q.Value != "PUBLIC_REGISTRY" {
			p.SkipReason = "unsupported purl qualifier or non-public package source"
			return
		}
	}
	if u.Version != "" && p.Version != "" && u.Version != p.Version {
		p.SkipReason = "purl and versionInfo conflict"
		return
	}
	if u.Version != "" {
		p.Version = u.Version
	}
	if strings.TrimSpace(p.Version) == "" || p.Version == "NOASSERTION" || p.Version == "NONE" {
		p.SkipReason = "missing package version"
		return
	}
	p.QueryName = u.Name
	switch u.Type {
	case "maven":
		if u.Namespace == "" {
			p.SkipReason = "Maven group is missing"
			return
		}
		p.QueryName = u.Namespace + ":" + u.Name
	case "npm", "golang":
		if u.Namespace != "" {
			p.QueryName = u.Namespace + "/" + u.Name
		}
	default:
		if u.Namespace != "" {
			p.SkipReason = "unexpected purl namespace"
		}
	}
}
