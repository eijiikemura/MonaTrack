// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package assets

import (
	"monatrack/internal/history"
	"time"
)

const LocalID = "local"

type Asset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
type SBOM struct {
	ID           string     `json:"id"`
	AssetID      string     `json:"assetId"`
	Collection   string     `json:"collection"`
	Name         string     `json:"name"`
	Format       string     `json:"format"`
	Hash         string     `json:"hash"`
	GeneratedAt  *time.Time `json:"generatedAt"`
	RegisteredAt time.Time  `json:"registeredAt"`
	Packages     int        `json:"packages"`
	Tool         string     `json:"tool"`
	Active       bool       `json:"active"`
	Scope        string     `json:"scope"`
}
type Catalog struct {
	SchemaVersion int        `json:"schemaVersion"`
	Assets        []Asset    `json:"assets"`
	SBOMs         []SBOM     `json:"sboms"`
	StaleDays     int        `json:"staleDays"`
	LastBatchAt   *time.Time `json:"lastBatchAt"`
}
type AssetInput struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}
type ImportRequest struct {
	AssetID    string `json:"assetId"`
	Collection string `json:"collection"`
	Name       string `json:"name"`
	File       string `json:"file"`
}
type CheckRequest struct {
	Scheduled    bool   `json:"-"`
	AssetID      string `json:"assetId"`
	SBOMID       string `json:"sbomId"`
	All          bool   `json:"all"`
	AllowNetwork bool   `json:"allowNetwork"`
}
type CheckItem struct {
	Asset  Asset          `json:"asset"`
	SBOM   SBOM           `json:"sbom"`
	Record history.Record `json:"record"`
	Code   int            `json:"code"`
}
type Batch struct {
	Items []CheckItem `json:"items"`
	Code  int         `json:"code"`
}
type Summary struct {
	Suppressed       int        `json:"suppressed,omitempty"`
	Asset            Asset      `json:"asset"`
	SBOMs            int        `json:"sboms"`
	ActiveSBOMs      int        `json:"activeSboms"`
	LastGeneratedAt  *time.Time `json:"lastGeneratedAt"`
	LastRegisteredAt *time.Time `json:"lastRegisteredAt"`
	LastCheckAt      *time.Time `json:"lastCheckAt"`
	Findings         int        `json:"findings"`
	Status           string     `json:"status"`
	Freshness        string     `json:"freshness"`
}
type Overview struct {
	Suppressed            int       `json:"suppressed,omitempty"`
	Catalog               Catalog   `json:"catalog"`
	Summaries             []Summary `json:"summaries"`
	UniqueVulnerabilities int       `json:"uniqueVulnerabilities"`
	Findings              int       `json:"findings"`
	AffectedAssets        int       `json:"affectedAssets"`
	StaleAssets           int       `json:"staleAssets"`
	ActiveSBOMs           int       `json:"activeSboms"`
}
type Detail struct {
	SBOM SBOM   `json:"sbom"`
	JSON string `json:"json"`
}
