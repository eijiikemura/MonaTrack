# Third-party notices

Phase 2 CLIがmacOS開発機・Windows amd64・Linux amd64/arm64で参照するproductionモジュールの一覧。
`go list -deps -json`を各ターゲットで取得し、公式モジュールソースのライセンス本文を同梱。
Apache/MIT/BSD/ISC条件で利用する。SPDX tools-golangはApache側を選択する。
補助ライブラリの副次ライセンス・NOTICE・PATENTSも各ディレクトリに保持する。
同梱ライセンスのCC文書用条項等は各依存の対象ファイルにのみ適用される。

再生成: `python3 scripts/update-licenses.py`。新規/不明なライセンスはスクリプトの結果も手動確認する。
Goバイナリ配布時には、使用したGo toolchainのLICENSE/PATENTSも同梱すること。
テスト専用依存はこの一覧に含めない。GUI導入時は一覧を更新する。

| Module | Version | Code license | Bundled text |
| --- | --- | --- | --- |
| bitbucket.org/creachadair/stringset | v0.0.14 | BSD-3-Clause | [License](third_party/licenses/bitbucket.org_creachadair_stringset) |
| deps.dev/util/maven | v0.0.0-20261124225914-319c5d33029f | Apache-2.0 | [License](third_party/licenses/deps.dev_util_maven) |
| deps.dev/util/semver | v0.0.0-20261124225914-319c5d33029f | Apache-2.0 | [License](third_party/licenses/deps.dev_util_semver) |
| github.com/Velocidex/json | v0.0.0-20220224052537-92f3c0326e5a | BSD-3-Clause | [License](third_party/licenses/github.com_Velocidex_json) |
| github.com/Velocidex/ordereddict | v0.0.0-20230909174157-2aa49cc5d11d | Apache-2.0 | [License](third_party/licenses/github.com_Velocidex_ordereddict) |
| github.com/Velocidex/yaml/v2 | v2.2.8 | Apache-2.0 | [License](third_party/licenses/github.com_Velocidex_yaml_v2) |
| github.com/anchore/go-lzo | v0.1.0 | MIT | [License](third_party/licenses/github.com_anchore_go-lzo) |
| github.com/anchore/go-struct-converter | v0.1.0 | Apache-2.0 | [License](third_party/licenses/github.com_anchore_go-struct-converter) |
| github.com/davecgh/go-spew | v1.1.2-0.20180830191138-d8f796af33cc | ISC | [License](third_party/licenses/github.com_davecgh_go-spew) |
| github.com/diskfs/go-diskfs | v1.9.4 | MIT | [License](third_party/licenses/github.com_diskfs_go-diskfs) |
| github.com/djherbis/times | v1.6.0 | MIT | [License](third_party/licenses/github.com_djherbis_times) |
| github.com/dsoprea/go-exfat | v0.0.0-20190906070738-5e932fbdb589 | MIT | [License](third_party/licenses/github.com_dsoprea_go-exfat) |
| github.com/dsoprea/go-logging | v0.0.0-20200710184922-b02d349568dd | MIT | [License](third_party/licenses/github.com_dsoprea_go-logging) |
| github.com/elliotwutingfeng/asciiset | v0.0.0-20260129054604-cfde2086bc57 | BSD-3-Clause | [License](third_party/licenses/github.com_elliotwutingfeng_asciiset) |
| github.com/go-errors/errors | v1.5.1 | MIT | [License](third_party/licenses/github.com_go-errors_errors) |
| github.com/go-git/gcfg | v1.5.1-0.20230307220236-3a3c6141e376 | BSD-3-Clause | [License](third_party/licenses/github.com_go-git_gcfg) |
| github.com/go-git/go-billy/v5 | v5.9.2 | Apache-2.0 | [License](third_party/licenses/github.com_go-git_go-billy_v5) |
| github.com/go-git/go-git/v5 | v5.19.3 | Apache-2.0 | [License](third_party/licenses/github.com_go-git_go-git_v5) |
| github.com/go-restruct/restruct | v1.2.0-alpha | ISC | [License](third_party/licenses/github.com_go-restruct_restruct) |
| github.com/gobwas/glob | v1.0.0 | MIT | [License](third_party/licenses/github.com_gobwas_glob) |
| github.com/google/osv-scalibr | v0.5.4 | Apache-2.0 | [License](third_party/licenses/github.com_google_osv-scalibr) |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause | [License](third_party/licenses/github.com_google_uuid) |
| github.com/jbenet/go-context | v0.0.0-20150711004518-d14ea06fba99 | MIT | [License](third_party/licenses/github.com_jbenet_go-context) |
| github.com/klauspost/compress | v1.20.0 | Apache-2.0 | [License](third_party/licenses/github.com_klauspost_compress) |
| github.com/lunixbochs/struc | v0.0.0-20241101090106-8d528fa2c543 | MIT | [License](third_party/licenses/github.com_lunixbochs_struc) |
| github.com/masahiro331/go-ext4-filesystem | v0.0.0-20260423010602-fe51f5b5e52b | Apache-2.0 | [License](third_party/licenses/github.com_masahiro331_go-ext4-filesystem) |
| github.com/opencontainers/go-digest | v1.0.0 | Apache-2.0 | [License](third_party/licenses/github.com_opencontainers_go-digest) |
| github.com/ossf/osv-schema/bindings/go | v0.0.0-20261026052736-6410c13304f9 | Apache-2.0 | [License](third_party/licenses/github.com_ossf_osv-schema_bindings_go) |
| github.com/package-url/packageurl-go | v0.1.7 | MIT | [License](third_party/licenses/github.com_package-url_packageurl-go) |
| github.com/pandatix/go-cvss | v0.6.4 | MIT | [License](third_party/licenses/github.com_pandatix_go-cvss) |
| github.com/pierrec/lz4/v4 | v4.1.30 | BSD-3-Clause | [License](third_party/licenses/github.com_pierrec_lz4_v4) |
| github.com/pkg/errors | v0.9.1 | BSD-2-Clause | [License](third_party/licenses/github.com_pkg_errors) |
| github.com/pkg/xattr | v0.4.12 | BSD-2-Clause | [License](third_party/licenses/github.com_pkg_xattr) |
| github.com/sirupsen/logrus | v1.10.2 | MIT | [License](third_party/licenses/github.com_sirupsen_logrus) |
| github.com/spdx/tools-golang | v0.5.7 | Apache-2.0 (dual-license Apache option selected) | [License](third_party/licenses/github.com_spdx_tools-golang) |
| github.com/tidwall/gjson | v1.20.0 | MIT | [License](third_party/licenses/github.com_tidwall_gjson) |
| github.com/tidwall/match | v1.2.0 | MIT | [License](third_party/licenses/github.com_tidwall_match) |
| github.com/tidwall/pretty | v1.2.1 | MIT | [License](third_party/licenses/github.com_tidwall_pretty) |
| github.com/ulikunitz/xz | v0.5.15 | BSD-2-Clause | [License](third_party/licenses/github.com_ulikunitz_xz) |
| go.uber.org/multierr | v1.11.0 | MIT | [License](third_party/licenses/go.uber.org_multierr) |
| go.uber.org/zap | v1.28.0 | MIT | [License](third_party/licenses/go.uber.org_zap) |
| go.yaml.in/yaml/v3 | v3.0.5 | Apache-2.0 AND MIT | [License](third_party/licenses/go.yaml.in_yaml_v3) |
| golang.org/x/mod | v0.42.0 | BSD-3-Clause | [License](third_party/licenses/golang.org_x_mod) |
| golang.org/x/net | v0.62.0 | BSD-3-Clause | [License](third_party/licenses/golang.org_x_net) |
| golang.org/x/sys | v0.49.0 | BSD-3-Clause | [License](third_party/licenses/golang.org_x_sys) |
| golang.org/x/text | v0.43.0 | BSD-3-Clause | [License](third_party/licenses/golang.org_x_text) |
| golang.org/x/xerrors | v0.0.0-20240903120638-7835f813f4da | BSD-3-Clause | [License](third_party/licenses/golang.org_x_xerrors) |
| google.golang.org/protobuf | v1.36.12 | BSD-3-Clause | [License](third_party/licenses/google.golang.org_protobuf) |
| gopkg.in/warnings.v0 | v0.1.2 | BSD-2-Clause | [License](third_party/licenses/gopkg.in_warnings.v0) |
| www.velocidex.com/golang/go-ntfs | v0.2.1 | Apache-2.0 | [License](third_party/licenses/www.velocidex.com_golang_go-ntfs) |
| www.velocidex.com/golang/regparser | v0.0.0-20250203141505-31e704a67ef7 | Apache-2.0 | [License](third_party/licenses/www.velocidex.com_golang_regparser) |
