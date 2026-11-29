// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package history

import (
	"monatrack/internal/vulnerability"
	"time"
)

type Change struct {
	Package       string    `json:"package"`
	Identity      string    `json:"identity"`
	Versions      []string  `json:"versions"`
	ID            string    `json:"id"`
	Aliases       []string  `json:"aliases"`
	State         string    `json:"state"`
	EventID       string    `json:"eventId"`
	RelatedEvents []string  `json:"relatedEvents,omitempty"`
	FirstSeen     time.Time `json:"firstSeen"`
}
type Delivery struct {
	Channel   string    `json:"channel"`
	EventID   string    `json:"eventId"`
	Status    string    `json:"status"`
	At        time.Time `json:"at"`
	ErrorCode string    `json:"errorCode,omitempty"`
}
type Record struct {
	AssetID       string                `json:"assetId,omitempty"`
	SBOMID        string                `json:"sbomId,omitempty"`
	AssetName     string                `json:"assetName,omitempty"`
	ScheduleKey   string                `json:"scheduleKey,omitempty"`
	ID            string                `json:"id"`
	Scope         string                `json:"scope"`
	Source        string                `json:"source"`
	Status        string                `json:"status"`
	StartedAt     time.Time             `json:"startedAt"`
	CompletedAt   time.Time             `json:"completedAt"`
	Scheduled     bool                  `json:"scheduled"`
	ErrorCode     string                `json:"errorCode,omitempty"`
	Partial       bool                  `json:"partial"`
	Report        *vulnerability.Report `json:"report,omitempty"`
	Changes       []Change              `json:"changes"`
	Notifications []Delivery            `json:"notifications"`
	SBOMHash      string                `json:"sbomHash,omitempty"`
}
type Baseline struct {
	At       time.Time `json:"at"`
	Findings []Change  `json:"findings"`
	SBOMHash string    `json:"sbomHash,omitempty"`
}
type Database struct {
	SchemaVersion int                 `json:"schemaVersion"`
	Records       []Record            `json:"records"`
	Baselines     map[string]Baseline `json:"baselines"`
	Deliveries    map[string]Delivery `json:"deliveries"`
}
