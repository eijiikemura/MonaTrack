// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package sbom

import (
	"strings"
	"testing"
)

func TestOSPackageNormalization(t *testing.T) {
	for _, tt := range []struct {
		purl, version, eco, name, queryVersion string
		matched                                bool
	}{
		{"pkg:deb/debian/libssl3@3.0.1-1?arch=amd64&distro=12&source=openssl&sourceversion=3.0.1-1", "3.0.1-1", "Debian:12", "openssl", "3.0.1-1", true},
		{"pkg:deb/ubuntu/libssl3@3.0.1-1?arch=amd64&distro=24.04&source=openssl", "3.0.1-1", "Ubuntu:24.04:LTS", "openssl", "3.0.1-1", true},
		{"pkg:apk/alpine/libcrypto3@3.5.1-r0?arch=aarch64&distro=3.22.1&origin=openssl", "3.5.1-r0", "Alpine:v3.22", "openssl", "3.5.1-r0", true},
		{"pkg:deb/debian/foo@1?distro=bookworm&source=foo", "1", "", "", "", false},
		{"pkg:deb/debian/foo@1?distro=12", "1", "", "", "", false},
		{"pkg:apk/alpine/foo@1?distro=3.22", "1", "", "", "", false},
		{"pkg:rpm/rocky/openssl@3.2.2-6.el9?distro=rocky-9.6&sourcerpm=openssl.src.rpm", "3.2.2-6.el9", "", "", "", false},
		{"pkg:deb/debian/foo@1?distro=12&source=foo", "2", "", "", "", false},
		{"pkg:deb/debian/foo@1?distro=12&source=foo&unknown=value", "1", "", "", "", false},
	} {
		t.Run(tt.purl, func(t *testing.T) {
			p := Package{Name: "binary", Version: tt.version}
			normalize(&p, tt.purl)
			if (p.SkipReason == "") != tt.matched {
				t.Fatalf("%+v", p)
			}
			if tt.matched && (p.Ecosystem != tt.eco || p.QueryName != tt.name || p.Version != tt.queryVersion || p.InstalledVersion != tt.version) {
				t.Fatalf("%+v", p)
			}
			if !tt.matched && strings.TrimSpace(p.SkipReason) == "" {
				t.Fatal("missing unmatched reason")
			}
		})
	}
}
