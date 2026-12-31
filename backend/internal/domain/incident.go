// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Incident represents a security incident
type Incident struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	TenantID     string `gorm:"index" json:"tenant_id"`
	Title        string `gorm:"index" json:"title"`
	Description  string `gorm:"type:text" json:"description"`
	IncidentType string `json:"incident_type"`         // vulnerability, breach, attack, data_loss, etc
	Severity     string `gorm:"index" json:"severity"` // critical, high, medium, low
	// PeakSeverity is the highest severity the incident ever reached (#1964). It
	// never goes down: the post-mortem obligation reads it, so lowering the
	// severity does not lift the obligation.
	PeakSeverity string `gorm:"type:varchar(16)" json:"peak_severity"`
	Status       string `gorm:"index" json:"status"`      // open, investigating, resolved, closed
	Source       string `json:"source"`                   // internal, external, third_party
	ExternalID   string `gorm:"index" json:"external_id"` // external system ref (TheHive, OpenCTI, etc)
	ReportedBy   string `json:"reported_by"`              // user who reported
	// ReporterName and ReporterDeleted are computed on read, never stored
	// (#1878): reported_by holds a user id, and nobody reads a UUID as a name.
	ReporterName    string         `gorm:"-" json:"reported_by_name,omitempty"`
	ReporterDeleted bool           `gorm:"-" json:"reported_by_deleted,omitempty"`
	AssignedTo      string         `json:"assigned_to"`          // Deprecated: free-text member, superseded by Ownership.AssigneeID
	RiskID          *uint          `gorm:"index" json:"risk_id"` // Deprecated: risks use UUIDs; see RiskIDs
	ImpactedAssets  datatypes.JSON `gorm:"type:jsonb" json:"impacted_assets"`

	// Real links. RiskID above is a *uint while risks are UUID-keyed, so
	// incident → risk was structurally impossible; these two carry the actual
	// ids and are what the UI resolves.
	RiskIDs  StringList `gorm:"type:jsonb" json:"risk_ids"`
	AssetIDs StringList `gorm:"type:jsonb" json:"asset_ids"`
	// ControlIDs are the tenant's internal controls this incident shows failed
	// or bypassed (#1933). Ids of the controls table, checked like the others.
	ControlIDs StringList `gorm:"type:jsonb" json:"control_ids"`

	// Links names each linked id, computed on the detail read only (#1933).
	Links *IncidentLinks `gorm:"-" json:"links,omitempty"`

	// Stakeholders are the people who must be told, and on which channels.
	Stakeholders IncidentStakeholderList `gorm:"type:jsonb" json:"stakeholders"`

	// Provenance. An incident that appeared on its own is unnerving until you can
	// see what opened it; these fields are what the "created automatically by
	// rule X from source Y" banner renders, with a link to the rule itself.
	Origin            string     `gorm:"type:varchar(24);index;default:'manual'" json:"origin"`
	OriginRuleID      *uuid.UUID `gorm:"type:uuid;index" json:"origin_rule_id,omitempty"`
	OriginRuleName    string     `gorm:"size:160" json:"origin_rule_name,omitempty"`
	OriginExecutionID *uuid.UUID `gorm:"type:uuid" json:"origin_execution_id,omitempty"`
	// OriginDetail names the concrete thing it came from: "CVE-2021-44228 on
	// web-prod-01", "scan job 42". Free text on purpose — every source phrases
	// its own evidence differently.
	OriginDetail string         `gorm:"type:text" json:"origin_detail,omitempty"`
	Timeline     datatypes.JSON `gorm:"type:jsonb" json:"timeline"` // array of events
	Resolution   string         `gorm:"type:text" json:"resolution"`
	ResolvedAt   *time.Time     `json:"resolved_at"`

	// The severity downgrade waiting for a second person, if any (#1964). Empty
	// DowngradeTo means none. The history of past requests is the timeline.
	DowngradeTo              string     `gorm:"type:varchar(16)" json:"downgrade_to,omitempty"`
	DowngradeReason          string     `gorm:"type:text" json:"downgrade_reason,omitempty"`
	DowngradeRequestedBy     string     `gorm:"type:varchar(64)" json:"downgrade_requested_by,omitempty"`
	DowngradeRequestedAt     *time.Time `json:"downgrade_requested_at,omitempty"`
	DowngradeRequestedByName string     `gorm:"-" json:"downgrade_requested_by_name,omitempty"`

	// Ownership — responsable / exécutant / validateur. Same embedded block as
	// Risk, Mitigation, RemediationPlan and Evidence.
	Ownership `gorm:"embedded"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// OwnershipBlock implements OwnedEntity.
func (i *Incident) OwnershipBlock() *Ownership { return &i.Ownership }

// BeforeCreate records the first severity as the peak, whoever creates the
// incident: the API, an automation rule, the scanner or a seed.
func (i *Incident) BeforeCreate(_ *gorm.DB) error {
	i.PeakSeverity = i.HighestSeverity()
	return nil
}

// HighestSeverity is the highest severity the incident ever reached. A row
// written before the peak was recorded falls back to its current severity.
func (i *Incident) HighestSeverity() string {
	return MaxIncidentSeverity(i.PeakSeverity, i.Severity)
}

// IncidentSeverityRank orders severities, 4 for critical down to 1 for low and
// 0 for anything else.
func IncidentSeverityRank(severity string) int {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	}
	return 0
}

// MaxIncidentSeverity returns the higher of two severities, b on a tie.
func MaxIncidentSeverity(a, b string) string {
	if IncidentSeverityRank(a) > IncidentSeverityRank(b) {
		return a
	}
	return b
}

// IncidentDowngradeRequest asks for a lower severity (#1964).
type IncidentDowngradeRequest struct {
	Severity string `json:"severity"`
	Reason   string `json:"reason"`
}

// IncidentDowngradeDecision answers a pending downgrade. Severity repeats the
// severity the decider was shown, so a request replaced in the meantime is
// never approved by mistake.
type IncidentDowngradeDecision struct {
	Decision string `json:"decision"` // approve | reject
	Severity string `json:"severity"`
	Comment  string `json:"comment"`
}

// IncidentTimeline represents an event in incident timeline
type IncidentTimeline struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	IncidentID uint           `gorm:"index" json:"incident_id"`
	Incident   Incident       `json:"incident,omitempty"`
	EventType  string         `json:"event_type"` // status_change, assignment, comment, action
	Message    string         `gorm:"type:text" json:"message"`
	Metadata   datatypes.JSON `gorm:"type:jsonb" json:"metadata"`
	CreatedBy  string         `json:"created_by"`
	CreatedAt  time.Time      `json:"created_at"`
}

// IncidentAction represents mitigation action for incident
type IncidentAction struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	IncidentID  uint      `gorm:"index" json:"incident_id"`
	Incident    Incident  `json:"incident,omitempty"`
	Title       string    `json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	AssignedTo  string    `json:"assigned_to"`
	DueDate     time.Time `json:"due_date"`
	Status      string    `json:"status"`   // pending, in_progress, completed
	Priority    string    `json:"priority"` // critical, high, medium, low
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// IncidentCreateRequest represents incident creation request
type IncidentCreateRequest struct {
	Title          string   `json:"title" binding:"required"`
	Description    string   `json:"description" binding:"required"`
	IncidentType   string   `json:"incident_type" binding:"required"`
	Severity       string   `json:"severity" binding:"required"`
	Source         string   `json:"source" binding:"required"`
	ReportedBy     string   `json:"reported_by" binding:"required"`
	RiskID         *uint    `json:"risk_id"`
	ImpactedAssets []string `json:"impacted_assets"`

	// Declaration fields: what this incident touches and who has to know.
	RiskIDs      []string              `json:"risk_ids"`
	AssetIDs     []string              `json:"asset_ids"`
	Stakeholders []IncidentStakeholder `json:"stakeholders"`

	// Provenance, set by automatic producers rather than by a human form.
	Origin            string     `json:"origin"`
	OriginRuleID      *uuid.UUID `json:"origin_rule_id"`
	OriginRuleName    string     `json:"origin_rule_name"`
	OriginExecutionID *uuid.UUID `json:"origin_execution_id"`
	OriginDetail      string     `json:"origin_detail"`
}

// IncidentUpdateRequest represents incident update request
type IncidentUpdateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Severity    string `json:"severity"`
	AssignedTo  string `json:"assigned_to"`
	Resolution  string `json:"resolution"`
}

// IncidentLink is one linked record as the sheet shows it. Deleted means the id
// is still on the incident but the record is gone, so Label is empty.
type IncidentLink struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Deleted bool   `json:"deleted,omitempty"`
}

// IncidentLinks is what an incident is linked to, named (#1933).
type IncidentLinks struct {
	Risks    []IncidentLink `json:"risks"`
	Assets   []IncidentLink `json:"assets"`
	Controls []IncidentLink `json:"controls"`
}

// IncidentLinksUpdateRequest replaces the links of an incident (#1933). A nil
// list leaves that kind unchanged; an empty list removes every link of it.
type IncidentLinksUpdateRequest struct {
	RiskIDs    *[]string `json:"risk_ids"`
	AssetIDs   *[]string `json:"asset_ids"`
	ControlIDs *[]string `json:"control_ids"`
}

// IncidentQuery filters for incident queries
type IncidentQuery struct {
	Status   string
	Severity string
	RiskID   *uint
	Type     string
	Limit    int
	Offset   int

	// Linked-record filters (#1933): canonical UUIDs, matched in the jsonb
	// lists. Empty means no filter.
	LinkedRiskID    string
	LinkedAssetID   string
	LinkedControlID string
}
