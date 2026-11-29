// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/google/osv-scalibr/common/windows/registry"

	spdxjson "github.com/spdx/tools-golang/json"
	"monatrack/internal/sbom"
	"os"
	"path/filepath"
	"testing"
)

func writeSystemFixture(t *testing.T, root, path, data string) {
	t.Helper()
	p := filepath.Join(root, path)
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestLinuxSystemDebianRoundtrip(t *testing.T) {
	root := t.TempDir()
	writeSystemFixture(t, root, "etc/os-release", "ID=debian\nVERSION_ID=12\nVERSION_CODENAME=bookworm\n")
	writeSystemFixture(t, root, "var/lib/dpkg/status", "Package: binary-lib\nStatus: install ok installed\nArchitecture: amd64\nVersion: 2.0-1+b1\nSource: upstream-lib (2.0-1)\n\nPackage: removed\nStatus: deinstall ok config-files\nArchitecture: amd64\nVersion: 1.0\n\n")
	r, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 100}, nil)
	if e != nil {
		t.Fatal(e)
	}
	if r.Coverage.Status != "complete" || r.Coverage.UniquePackages != 1 {
		t.Fatalf("coverage: %+v", r.Coverage)
	}
	var b bytes.Buffer
	if e = spdxjson.Write(r.Document, &b); e != nil {
		t.Fatal(e)
	}
	pp, e := sbom.ReadSPDX(&b)
	if e != nil {
		t.Fatal(e)
	}
	matched := 0
	for _, p := range pp {
		if p.SkipReason == "" {
			matched++
			if p.QueryName != "upstream-lib" || p.Version != "2.0-1" || p.InstalledVersion != "2.0-1+b1" || p.Ecosystem != "Debian:12" {
				t.Fatalf("package: %+v", p)
			}
		}
	}
	if matched != 1 {
		t.Fatalf("no source match: %+v", pp)
	}
}
func TestLinuxSystemAlpineAndLimits(t *testing.T) {
	root := t.TempDir()
	writeSystemFixture(t, root, "etc/os-release", "ID=alpine\nVERSION_ID=3.22.1\n")
	writeSystemFixture(t, root, "lib/apk/db/installed", "P:libcrypto3\nV:3.5.1-r0\nA:aarch64\no:openssl\n\nP:busybox\nV:1.37-r1\nA:aarch64\no:busybox\n\n")
	r, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 1}, nil)
	if e != nil {
		t.Fatal(e)
	}
	if r.Coverage.Status != "partial" || r.Coverage.UniquePackages != 1 {
		t.Fatalf("%+v", r.Coverage)
	}
	var b bytes.Buffer
	spdxjson.Write(r.Document, &b)
	pp, e := sbom.ReadSPDX(&b)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, p := range pp {
		if p.SkipReason == "" {
			n++
			if p.QueryName != "openssl" || p.Ecosystem != "Alpine:v3.22" {
				t.Fatalf("%+v", p)
			}
		}
	}
	if n != 1 {
		t.Fatalf("%+v", pp)
	}
}
func TestLinuxSystemFailuresAndRPM(t *testing.T) {
	root := t.TempDir()
	if _, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 100}, nil); e == nil {
		t.Fatal("missing DB succeeded")
	}
	writeSystemFixture(t, root, "etc/os-release", "ID=rocky\nVERSION_ID=9.6\n")
	r, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 100}, func(context.Context) ([]byte, error) { return nil, errors.New("unavailable") })
	if e != nil || r.Coverage.Status != "partial" {
		t.Fatalf("%+v %v", r, e)
	}
	raw := []byte("openssl-libs\t3.2.2\t6.el9\t1\taarch64\topenssl-3.2.2-6.el9.src.rpm\tRocky\n")
	pp, e := parseRPMQuery(context.Background(), raw, map[string]string{"ID": "rocky", "VERSION_ID": "9.6"})
	if e != nil || len(pp) != 1 {
		t.Fatalf("%+v %v", pp, e)
	}
	if _, e = parseRPMQuery(context.Background(), []byte("bad"), nil); e == nil {
		t.Fatal("malformed RPM accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = scanLinuxRoot(ctx, root, SystemOptions{MaxPackages: 100}, nil); !errors.Is(e, context.Canceled) {
		t.Fatalf("%v", e)
	}
}
func TestLargeSystemInventoryRoundtrip(t *testing.T) {
	root := t.TempDir()
	writeSystemFixture(t, root, "etc/os-release", "ID=debian\nVERSION_ID=12\n")
	var b bytes.Buffer
	for i := 0; i < 4000; i++ {
		fmt.Fprintf(&b, "Package: package-%04d\nStatus: install ok installed\nArchitecture: arm64\nVersion: 1.0-1\n\n", i)
	}
	writeSystemFixture(t, root, "var/lib/dpkg/status", b.String())
	r, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 4000}, nil)
	if e != nil {
		t.Fatal(e)
	}
	b.Reset()
	if e = spdxjson.Write(r.Document, &b); e != nil {
		t.Fatal(e)
	}
	if _, e = sbom.ReadSPDX(&b); e != nil {
		t.Fatal(e)
	}
}

// The official Windows extractor runs against a fake registry on every host.
type mockReg struct {
	registry.Registry
	keys   map[string]*mockKey
	denied string
}

func (r *mockReg) OpenKey(h, p string) (registry.Key, error) {
	if r.denied != "" && p == r.denied {
		return nil, os.ErrPermission
	}
	if k := r.keys[h+"/"+p]; k != nil {
		return k, nil
	}
	return nil, os.ErrNotExist
}
func (r *mockReg) Close() error { return nil }

type mockOpener struct{ r registry.Registry }

func (o mockOpener) Open() (registry.Registry, error) { return o.r, nil }

type mockKey struct {
	registry.Key
	names  []string
	values map[string]string
}

func (k *mockKey) Close() error                   { return nil }
func (k *mockKey) SubkeyNames() ([]string, error) { return k.names, nil }
func (k *mockKey) ValueString(n string) (string, error) {
	if v, ok := k.values[n]; ok {
		return v, nil
	}
	return "", os.ErrNotExist
}
func TestRegistryAudit(t *testing.T) {
	cov := systemCoverage("test", SystemOptions{MaxPackages: 10})
	a := &registryAudit{ctx: context.Background(), source: mockOpener{&mockReg{keys: map[string]*mockKey{"HKLM/test": {names: []string{"one", "two"}, values: map[string]string{"DisplayName": "Example"}}}}}, cov: &cov, maxOps: 20, maxNames: 1}
	r, e := a.Open()
	if e != nil {
		t.Fatal(e)
	}
	k, e := r.OpenKey("HKLM", "test")
	if e != nil {
		t.Fatal(e)
	}
	nn, e := k.SubkeyNames()
	if e != nil || len(nn) != 1 {
		t.Fatalf("%v %v", nn, e)
	}
	if _, e = k.ValueString("DisplayVersion"); e == nil {
		t.Fatal("missing version accepted")
	}
	if len(cov.Issues) < 2 {
		t.Fatal(cov.Issues)
	}
	a.maxOps = a.ops
	if _, e = a.Open(); e == nil {
		t.Fatal("budget ignored")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.ctx = ctx
	if _, e = a.Open(); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}

func TestSystemDBAndReleaseBoundaries(t *testing.T) {
	root := t.TempDir()
	writeSystemFixture(t, root, "usr/lib/os-release", "ID=debian\nVERSION_ID=12\n")
	if e := os.MkdirAll(filepath.Join(root, "etc"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("../usr/lib/os-release", filepath.Join(root, "etc/os-release")); e != nil {
		t.Skip(e)
	}
	writeSystemFixture(t, root, "var/lib/dpkg/status", "Package: demo\nStatus: install ok installed\nVersion: 1\nArchitecture: arm64\n\n")
	r, e := scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 10}, nil)
	if e != nil || r.Coverage.Status != "complete" {
		t.Fatalf("%+v %v", r, e)
	}
	if e := os.Remove(filepath.Join(root, "etc/os-release")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("/outside-root", filepath.Join(root, "etc/os-release")); e != nil {
		t.Fatal(e)
	}
	// An absolute escape is rejected and reported, rather than reading host data.
	r, e = scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 10}, nil)
	if e != nil || r.Coverage.Status != "partial" || len(r.Coverage.Issues) == 0 {
		t.Fatalf("%+v %v", r, e)
	}
	if e := os.Remove(filepath.Join(root, "var/lib/dpkg/status")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("/etc/passwd", filepath.Join(root, "var/lib/dpkg/status")); e != nil {
		t.Fatal(e)
	}
	r, e = scanLinuxRoot(context.Background(), root, SystemOptions{MaxPackages: 10}, nil)
	if e != nil || r.Coverage.Status != "partial" {
		t.Fatalf("%+v %v", r, e)
	}
}
