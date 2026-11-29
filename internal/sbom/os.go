// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"regexp"
	"strings"

	apkmeta "github.com/google/osv-scalibr/extractor/filesystem/os/apk/metadata"
	dpkgmeta "github.com/google/osv-scalibr/extractor/filesystem/os/dpkg/metadata"
	osecosystem "github.com/google/osv-scalibr/extractor/filesystem/os/ecosystem"
	purl "github.com/package-url/packageurl-go"
)

var distroVersion = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*$`)

// OS packages retain installed identity while matching source-package advisories.
func normalizeOS(p *Package, u purl.PackageURL) {
	p.SkipReason = "unsupported or incomplete OS package identification"
	if u.Subpath != "" || u.Version == "" || (p.Version != "" && p.Version != u.Version) {
		return
	}
	q := map[string]string{}
	for _, v := range u.Qualifiers {
		switch v.Key {
		case "arch", "distro", "source", "sourceversion", "origin", "epoch", "upstream", "sourcerpm":
			q[v.Key] = v.Value
		default:
			return
		}
	}
	original := u.Version
	sourceName := u.Name
	version := u.Version
	switch {
	case u.Type == "deb" && (u.Namespace == "debian" || u.Namespace == "ubuntu"):
		distro := q["distro"]
		id := strings.TrimPrefix(distro, u.Namespace+"-")
		if id == "" {
			return
		}
		// The producer includes numeric distro versions. External codenames remain
		// unmatched rather than guessing a release or upstream source identity.
		if !distroVersion.MatchString(id) {
			return
		}
		if q["source"] != "" {
			sourceName = q["source"]
		} else if q["arch"] != "source" {
			p.SkipReason = "OS binary package lacks source package identity"
			return
		}
		if q["sourceversion"] != "" {
			version = q["sourceversion"]
		}
		eco := osecosystem.MakeEcosystem(&dpkgmeta.Metadata{OSID: u.Namespace, OSVersionID: id})
		if eco.IsEmpty() || eco.Suffix == "" {
			return
		}
		p.Ecosystem = eco.String()
		// Canonical OSV ecosystems include the LTS suffix; SCALIBR's generic
		// metadata mapper currently omits it. Only explicitly known releases map.
		if u.Namespace == "ubuntu" {
			if strings.Contains(strings.ToLower(version), "esm") || strings.Contains(strings.ToLower(sourceName), "fips") || strings.Contains(strings.ToLower(sourceName), "realtime") {
				p.Ecosystem = ""
				p.SkipReason = "Ubuntu Pro/FIPS/realtime matching is not yet supported"
				return
			}
			switch id {
			case "14.04", "16.04", "18.04", "20.04", "22.04", "24.04":
				p.Ecosystem += ":LTS"
			case "23.10", "24.10", "25.04", "25.10":
			default:
				p.Ecosystem = ""
				return
			}
		}
	case u.Type == "apk" && u.Namespace == "alpine":
		id := strings.TrimPrefix(q["distro"], "v")
		if !strings.Contains(id, ".") || !distroVersion.MatchString(id) {
			return
		}
		if q["origin"] != "" {
			sourceName = q["origin"]
		} else if q["arch"] != "source" {
			p.SkipReason = "APK package lacks origin/source identity"
			return
		}
		p.Ecosystem = osecosystem.MakeEcosystem(&apkmeta.Metadata{OSID: "alpine", OSVersionID: id}).String()
	case u.Type == "rpm":
		p.SkipReason = "RPM inventory collected; distro advisory matching is not yet supported"
		return
	default:
		return
	}
	if strings.TrimSpace(sourceName) == "" || strings.ContainsAny(sourceName, "\r\n\t /\\") || version == "" {
		return
	}
	p.QueryName = sourceName
	p.Version = version
	p.InstalledVersion = original
	p.SkipReason = ""
}
