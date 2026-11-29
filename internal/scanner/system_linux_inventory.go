// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package scanner

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	cpb "github.com/google/osv-scalibr/binary/proto/config_go_proto"
	"github.com/google/osv-scalibr/extractor"
	"github.com/google/osv-scalibr/extractor/filesystem"
	"github.com/google/osv-scalibr/extractor/filesystem/os/apk"
	"github.com/google/osv-scalibr/extractor/filesystem/os/dpkg"
	dpkgmeta "github.com/google/osv-scalibr/extractor/filesystem/os/dpkg/metadata"
	"github.com/google/osv-scalibr/extractor/filesystem/os/osrelease"
	rpmmeta "github.com/google/osv-scalibr/extractor/filesystem/os/rpm/metadata"
	"monatrack/internal/storage"
)

// Inventory reads only explicitly named DB files. Tests use an isolated root.
func scanLinuxRoot(ctx context.Context, root string, o SystemOptions, runRPM func(context.Context) ([]byte, error)) (*Result, error) {
	cov := systemCoverage(root, o)
	cov.OS = "linux"
	rooted, e := os.OpenRoot(root)
	if e != nil {
		return nil, errors.New("system_root_unavailable")
	}
	defer rooted.Close()
	view := &inventoryFS{root: root, fs: rooted.FS()}
	release, e := osrelease.GetOSRelease(view)
	if e != nil {
		cov.Issues = append(cov.Issues, Issue{Path: "etc/os-release", Reason: "OS release unavailable; distro matching may be incomplete"})
	}
	paths := []struct {
		path    string
		factory func(*cpb.PluginConfig) (filesystem.Extractor, error)
	}{{"var/lib/dpkg/status", dpkg.New}, {"lib/apk/db/installed", apk.New}}
	pp := []*extractor.Package{}
	present := false
	for _, entry := range paths {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		_, statErr := os.Lstat(filepath.Join(root, entry.path))
		if os.IsNotExist(statErr) {
			continue
		}
		present = true
		plugin, e := entry.factory(&cpb.PluginConfig{MaxFileSizeBytes: MaxSystemInput})
		if e != nil {
			return nil, errors.New("system_extractor_unavailable")
		}
		t := TargetSummary{Path: entry.path, Extractor: plugin.Name(), Status: "complete", Runs: 1}
		cov.Plugins = append(cov.Plugins, Plugin{Name: plugin.Name(), Version: plugin.Version()})
		data, e := storage.ReadRegular(filepath.Join(root, entry.path), MaxSystemInput)
		if e != nil {
			t.Status = "failed"
			t.Issues = 1
			cov.Issues = append(cov.Issues, Issue{Path: entry.path, Plugin: plugin.Name(), Reason: "package DB unreadable, non-regular, or exceeds size limit"})
		} else {
			inv, extractErr := plugin.Extract(ctx, &filesystem.ScanInput{FS: view, Path: entry.path, Root: root, Reader: bytes.NewReader(data)})
			if extractErr != nil {
				t.Status = "partial"
				t.Issues++
				cov.Issues = append(cov.Issues, Issue{Path: entry.path, Plugin: plugin.Name(), Reason: "package DB parsing did not complete"})
			}
			for _, p := range inv.Packages {
				p.Plugins = []string{plugin.Name()}
				p.ScanRoot = root
				if m, ok := p.Metadata.(*dpkgmeta.Metadata); ok {
					m.OSVersionCodename = ""
					if m.SourceName == "" {
						m.SourceName = p.Name
					}
					if m.SourceVersion == "" {
						m.SourceVersion = p.Version
					}
				}
			}
			t.Packages = len(inv.Packages)
			t.UniquePackages = t.Packages
			pp = append(pp, inv.Packages...)
		}
		cov.Targets = append(cov.Targets, t)
		cov.ExtractedFiles++
	}
	rpmDistro := strings.Contains(" rhel rocky almalinux centos fedora sles opensuse-leap opensuse-tumbleweed mageia azurelinux ", " "+release["ID"]+" ") && release["ID"] != ""
	for _, path := range []string{"usr/lib/sysimage/rpm", "var/lib/rpm", "usr/share/rpm"} {
		if info, e := os.Stat(filepath.Join(root, path)); e == nil && info.IsDir() {
			rpmDistro = true
		}
	}
	if rpmDistro {
		present = true
		t := TargetSummary{Path: "rpm package database", Extractor: "os/rpm-native", Runs: 1, Status: "complete"}
		cov.Plugins = append(cov.Plugins, Plugin{Name: t.Extractor, Version: 1})
		if runRPM == nil {
			e = errors.New("rpm_query_unavailable")
		} else {
			var b []byte
			b, e = runRPM(ctx)
			if e == nil {
				var rp []*extractor.Package
				rp, e = parseRPMQuery(ctx, b, release)
				pp = append(pp, rp...)
				t.Packages = len(rp)
				t.UniquePackages = t.Packages
			}
		}
		if e != nil {
			t.Status = "failed"
			t.Issues = 1
			cov.Issues = append(cov.Issues, Issue{Path: t.Path, Plugin: t.Extractor, Reason: "read-only rpm query failed or rpm is unavailable"})
		}
		cov.Targets = append(cov.Targets, t)
		cov.ExtractedFiles++
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !present {
		return nil, errors.New("system_package_database_not_found")
	}
	return systemDocument(ctx, cov, pp, o)
}

type inventoryFS struct {
	root string
	fs   fs.FS
}

func (v *inventoryFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, fs.ErrInvalid
	}
	// os-release commonly is a symlink within the root. os.Root confines traversal.
	if name == "etc/os-release" || name == "usr/lib/os-release" {
		f, e := v.fs.Open(name)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
			return nil, fs.ErrInvalid
		}
		data, e := readSmall(f, 65536)
		if e != nil {
			return nil, e
		}
		return &memoryInventoryFile{Reader: *bytes.NewReader(data), info: info}, nil
	}
	return nil, fs.ErrPermission
}
func (v *inventoryFS) Stat(name string) (fs.FileInfo, error)      { return fs.Stat(v.fs, name) }
func (v *inventoryFS) ReadDir(name string) ([]fs.DirEntry, error) { return nil, fs.ErrPermission }

type memoryInventoryFile struct {
	bytes.Reader
	info fs.FileInfo
}

func (f *memoryInventoryFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (*memoryInventoryFile) Close() error                 { return nil }
func parseRPMQuery(ctx context.Context, data []byte, release map[string]string) ([]*extractor.Package, error) {
	pp := []*extractor.Package{}
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if ctx.Err() != nil {
			return pp, ctx.Err()
		}
		if line == "" {
			continue
		}
		v := strings.Split(line, "\t")
		if len(v) != 7 || v[0] == "" || v[1] == "" || v[2] == "" {
			return pp, errors.New("rpm_output_invalid")
		}
		epoch := 0
		if v[3] != "(none)" && v[3] != "" {
			var e error
			epoch, e = strconv.Atoi(v[3])
			if e != nil || epoch < 0 {
				return pp, errors.New("rpm_output_invalid")
			}
		}
		pp = append(pp, &extractor.Package{Name: v[0], Version: v[1] + "-" + v[2], PURLType: "rpm", ScanRoot: "/", Plugins: []string{"os/rpm-native"}, Metadata: &rpmmeta.Metadata{PackageName: v[0], Epoch: epoch, Architecture: v[4], SourceRPM: v[5], Vendor: v[6], OSID: release["ID"], OSVersionID: release["VERSION_ID"], OSName: release["NAME"], OSCPEName: release["CPE_NAME"]}})
	}
	return pp, nil
}
