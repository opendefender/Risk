// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package automation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	appauto "github.com/opendefender/openrisk/internal/application/automation"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/pkg/ticketing"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// Risk actions — create / assign / resolve on the real Risk entity.
// ---------------------------------------------------------------------------

// RiskOpener scores a risk, links its asset and writes both
// (application/risk.OpenSystemRiskUseCase).
type RiskOpener interface {
	Execute(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, assetID *uuid.UUID) error
}

// RiskActions implements appauto.RiskCreator, RiskAssigner and RiskResolver on
// top of the GORM risk + user repositories.
type RiskActions struct {
	risks  *repository.GormRiskRepository
	users  *repository.GormUserRepository
	db     *gorm.DB
	logger zerolog.Logger
	opener RiskOpener
	gate   ResolveGate
}

// ResolveGate says whether a risk may be marked mitigated by a rule
// (application/risk.TransitionRiskStateUseCase).
type ResolveGate interface {
	CheckResolved(ctx context.Context, tenantID, riskID uuid.UUID) error
}

// WithResolveGate attaches the check Resolve runs first. Without it, Resolve
// refuses.
func (a *RiskActions) WithResolveGate(g ResolveGate) *RiskActions {
	a.gate = g
	return a
}

// NewRiskActions builds the risk action adapter.
func NewRiskActions(risks *repository.GormRiskRepository, users *repository.GormUserRepository, db *gorm.DB, logger zerolog.Logger, opener RiskOpener) *RiskActions {
	return &RiskActions{risks: risks, users: users, db: db, logger: logger, opener: opener}
}

var (
	_ appauto.RiskCreator     = (*RiskActions)(nil)
	_ appauto.RiskAssigner    = (*RiskActions)(nil)
	_ appauto.RiskResolver    = (*RiskActions)(nil)
	_ appauto.RiskStateLookup = (*RiskActions)(nil)
)

// IsRiskResolved reports whether a risk has reached a resolved state, used by
// the SLA auto-close sweep.
func (a *RiskActions) IsRiskResolved(ctx context.Context, tenantID, riskID uuid.UUID) (bool, error) {
	risk, err := a.risks.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return false, err
	}
	switch risk.Status {
	case domain.RiskMitigated, domain.RiskClosed, domain.RiskAccepted,
		domain.StatusMitigated, domain.StatusAccepted:
		return true, nil
	default:
		return false, nil
	}
}

// EnsureRisk reuses an existing risk for the CVE (idempotent) or opens a new one.
func (a *RiskActions) EnsureRisk(ctx context.Context, req appauto.RiskRequest) (appauto.RiskResult, error) {
	if req.TenantID == uuid.Nil {
		return appauto.RiskResult{}, domain.NewForbiddenError("no tenant in context")
	}
	if strings.TrimSpace(req.CVEID) != "" {
		if existing, err := a.risks.GetByCVE(ctx, req.CVEID, req.TenantID); err == nil && existing != nil {
			return appauto.RiskResult{RiskID: existing.ID, Created: false}, nil
		}
	}
	prob, impact := severityToRisk(req.Severity)
	title := req.Title
	if title == "" {
		title = "Automated risk"
	}
	r := &domain.Risk{
		ID:             uuid.New(),
		Name:           title,
		Title:          title,
		Description:    "Opened automatically by OpenDefender Risk Security Automation.",
		Probability:    prob,
		Impact:         impact,
		Status:         domain.RiskOpen,
		LifecyclePhase: domain.PhaseIdentified,
		Source:         domain.SourceScanAuto,
		CreatedBy:      req.CreatedBy,
	}
	if req.CVEID != "" {
		cve := req.CVEID
		r.SourceCVEID = &cve
	}
	err := a.opener.Execute(ctx, req.TenantID, r, req.AssetID)
	if req.AssetID != nil && errors.Is(err, domain.ErrNotFound) {
		// The rule still has to open its risk when the trigger's asset is gone
		// or is not the tenant's: it opens with no asset.
		a.logger.Warn().Str("tenant_id", req.TenantID.String()).Str("asset_id", req.AssetID.String()).
			Msg("automation risk: asset not found, opening the risk without it")
		err = a.opener.Execute(ctx, req.TenantID, r, nil)
	}
	if err != nil {
		return appauto.RiskResult{}, fmt.Errorf("automation: open risk: %w", err)
	}
	return appauto.RiskResult{RiskID: r.ID, Created: true}, nil
}

// Assign resolves a target (user id / email / role) to a user and assigns the risk.
func (a *RiskActions) Assign(ctx context.Context, tenantID, riskID uuid.UUID, target string) (uuid.UUID, error) {
	assignee, err := a.resolveAssignee(ctx, tenantID, target)
	if err != nil {
		return uuid.Nil, err
	}
	if assignee == uuid.Nil {
		return uuid.Nil, fmt.Errorf("no assignee resolved for target %q", target)
	}
	risk, err := a.risks.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return uuid.Nil, err
	}
	risk.AssignedTo = &assignee
	if err := a.risks.Update(ctx, risk); err != nil {
		return uuid.Nil, err
	}
	return assignee, nil
}

// Resolve marks a risk mitigated on a confirmed remediation, unless one of its
// mitigations is still open (#1965).
func (a *RiskActions) Resolve(ctx context.Context, tenantID, riskID uuid.UUID) error {
	risk, err := a.risks.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return err
	}
	if risk == nil {
		return domain.ErrNotFound
	}
	if a.gate == nil {
		return errors.New("automation: the resolve check is not wired")
	}
	if err := a.gate.CheckResolved(ctx, tenantID, riskID); err != nil {
		return err
	}
	now := time.Now()
	risk.Status = domain.RiskMitigated
	risk.LastMitigatedAt = &now
	return a.risks.Update(ctx, risk)
}

func (a *RiskActions) resolveAssignee(ctx context.Context, tenantID uuid.UUID, target string) (uuid.UUID, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		// Default: first admin of the tenant.
		return a.firstMemberWithRole(ctx, tenantID, domain.RoleAdmin, domain.RoleRoot), nil
	}
	if id, err := uuid.Parse(target); err == nil {
		return id, nil
	}
	if strings.Contains(target, "@") && a.users != nil {
		if u, err := a.users.GetByEmail(ctx, target); err == nil && u != nil {
			return u.ID, nil
		}
	}
	// Treat as a role.
	switch strings.ToLower(target) {
	case "admin", "manager":
		return a.firstMemberWithRole(ctx, tenantID, domain.RoleAdmin, domain.RoleRoot), nil
	case "root":
		return a.firstMemberWithRole(ctx, tenantID, domain.RoleRoot), nil
	}
	return uuid.Nil, nil
}

func (a *RiskActions) firstMemberWithRole(ctx context.Context, tenantID uuid.UUID, roles ...domain.MemberRole) uuid.UUID {
	// Pluck requires a slice destination — plucking into a scalar silently yields
	// nothing. Fetch into a slice and take the first.
	var ids []uuid.UUID
	if err := a.db.WithContext(ctx).
		Model(&domain.OrganizationMember{}).
		Where("organization_id = ? AND role IN ?", tenantID, roles).
		Order("created_at ASC").
		Limit(1).
		Pluck("user_id", &ids).Error; err != nil {
		a.logger.Debug().Err(err).Msg("automation assign: member lookup failed")
	}
	if len(ids) > 0 {
		return ids[0]
	}
	return uuid.Nil
}

func severityToRisk(sev string) (prob, impact float64) {
	switch strings.ToLower(sev) {
	case "critical":
		return 0.9, 9.0
	case "high":
		return 0.7, 7.0
	case "medium":
		return 0.5, 5.0
	default:
		return 0.3, 3.0
	}
}

// ---------------------------------------------------------------------------
// Ticket action — reuse the tenant ITSM config + pkg/ticketing.
// ---------------------------------------------------------------------------

// credDecryptor is the AES-GCM credential cipher (scanner.CredentialCipher).
type credDecryptor interface {
	DecryptCredentials(ciphertext string) (map[string]string, error)
}

// Ticketer implements appauto.Ticketer using the tenant's VulnTicketingConfig.
type Ticketer struct {
	integrations domain.VulnIntegrationRepository
	cipher       credDecryptor
}

// NewTicketer builds the ITSM ticket adapter.
func NewTicketer(integrations domain.VulnIntegrationRepository, cipher credDecryptor) *Ticketer {
	return &Ticketer{integrations: integrations, cipher: cipher}
}

var _ appauto.Ticketer = (*Ticketer)(nil)

// OpenTicket opens a ticket via the tenant's configured provider.
func (t *Ticketer) OpenTicket(ctx context.Context, req appauto.TicketRequest) (appauto.TicketResult, error) {
	cfg, err := t.integrations.GetTicketing(ctx, req.TenantID)
	if err != nil {
		return appauto.TicketResult{}, err
	}
	if cfg == nil || !cfg.Enabled || cfg.Provider == domain.TicketProviderNone {
		return appauto.TicketResult{}, fmt.Errorf("ITSM ticketing not configured")
	}
	providerName := req.Provider
	if providerName == "" {
		providerName = string(cfg.Provider)
	}
	provider, ok := ticketing.ProviderFor(providerName)
	if !ok {
		return appauto.TicketResult{}, fmt.Errorf("unknown ticket provider %q", providerName)
	}
	creds, err := t.cipher.DecryptCredentials(cfg.EncryptedCredentials)
	if err != nil {
		return appauto.TicketResult{}, err
	}
	tk, err := provider.Create(ctx, ticketing.CreateRequest{
		BaseURL:        cfg.BaseURL,
		Credentials:    creds,
		ProjectOrTable: cfg.ProjectOrTable,
		IssueType:      cfg.DefaultIssueType,
		Summary:        req.Summary,
		Description:    req.Description,
		Priority:       strings.ToLower(req.Severity),
		Labels:         req.Labels,
	})
	if err != nil {
		return appauto.TicketResult{}, err
	}
	return appauto.TicketResult{Provider: tk.Provider, Key: tk.Key, URL: tk.URL}, nil
}

// ---------------------------------------------------------------------------
// Scan action — trigger a real scan to confirm exposure.
// ---------------------------------------------------------------------------

// scanTrigger is the slice of the scanner TriggerScanUseCase this adapter needs.
type scanTrigger interface {
	Execute(ctx context.Context, tenantID, triggeredBy, configID uuid.UUID) (*domain.ScanJob, error)
}

// ScanAction implements appauto.AssetScanner. The scanner is scan-config based,
// so a "targeted asset scan" is fulfilled by triggering the tenant's first
// enabled scan config as an exposure-confirmation run. Honest limitation: it is
// not filtered to the single asset (documented).
type ScanAction struct {
	configs domain.ScanConfigRepository
	trigger scanTrigger
	logger  zerolog.Logger
}

// NewScanAction builds the scan adapter.
func NewScanAction(configs domain.ScanConfigRepository, trigger scanTrigger, logger zerolog.Logger) *ScanAction {
	return &ScanAction{configs: configs, trigger: trigger, logger: logger}
}

var _ appauto.AssetScanner = (*ScanAction)(nil)

// ScanAsset triggers the tenant's first enabled scan config. Returns its job ID.
func (s *ScanAction) ScanAsset(ctx context.Context, tenantID, assetID uuid.UUID) (string, error) {
	configs, err := s.configs.List(ctx, tenantID)
	if err != nil {
		return "", err
	}
	for i := range configs {
		cfg := configs[i]
		if !cfg.Enabled {
			continue
		}
		job, err := s.trigger.Execute(ctx, tenantID, uuid.Nil, cfg.ID)
		if err != nil {
			s.logger.Debug().Err(err).Str("config", cfg.ID.String()).Msg("automation scan: trigger skipped")
			continue
		}
		return job.ID.String(), nil
	}
	return "", fmt.Errorf("no enabled scan config to confirm exposure")
}
