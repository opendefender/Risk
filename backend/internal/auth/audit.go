// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/clientip"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/pkg/monitoring"
)

// AuditAction represents different audit actions
type AuditAction string

const (
	AuditActionLogin   AuditAction = "login"
	AuditActionRefresh AuditAction = "refresh"
	// AuditActionRefreshReuse records a detected refresh-token reuse: a spent token
	// replayed, or two requests racing to rotate one. It revokes the token family,
	// so it is a genuine security event distinct from an ordinary failed refresh.
	AuditActionRefreshReuse AuditAction = "refresh_reuse"
	AuditActionLogout       AuditAction = "logout"
	AuditActionMfaSetup     AuditAction = "mfa_setup"
	AuditActionMfaVerify    AuditAction = "mfa_verify"
	AuditActionSwitchOrg    AuditAction = "switch_org"
	AuditActionPatCreate    AuditAction = "pat_create"
	AuditActionPatRevoke    AuditAction = "pat_revoke"
	AuditActionPatUse       AuditAction = "pat_use"
	// AuditActionSetupAdmin records an attempt to create the first administrator
	// from the setup page (#1917). The setup token is never written.
	AuditActionSetupAdmin AuditAction = "setup_admin"

	// AuditActionMfaDisable records a request to remove the second factor
	// (#754). Failures carry a reason ("wrong_password", "wrong_code",
	// "mfa_required_by_role", "no_local_password", "not_enrolled"): repeated
	// wrong passwords or codes here are a session thief guessing.
	AuditActionMfaDisable AuditAction = "mfa_disable"

	// AuditActionMfaBackupCodesRegenerate records a request for new backup
	// codes (#1032). Failures carry a reason ("wrong_password", "wrong_code",
	// "not_enrolled", "too_many_attempts"): new codes are a second factor, and
	// repeated wrong proofs here are someone trying to mint one.
	AuditActionMfaBackupCodesRegenerate AuditAction = "mfa_backup_codes_regenerate"

	// Password reset. Both halves are recorded, and failures carry a reason
	// ("rate_limited", "invalid_token", "weak_password"), because a burst of
	// invalid-token attempts is what a reset-link brute force looks like.
	AuditActionPasswordResetRequest AuditAction = "password_reset_request"
	AuditActionPasswordResetConfirm AuditAction = "password_reset_confirm"
	// In-session password change (#720). Failures carry a reason
	// ("wrong_current_password", "weak_password", "no_local_password").
	AuditActionPasswordChange AuditAction = "password_change"

	// AuditActionEmailChangeRequest and AuditActionEmailChange record the two legs
	// of an account email change (#1916): the request (a link sent to the new
	// address) and the confirmation that moved the address.
	AuditActionEmailChangeRequest AuditAction = "email_change_request"
	AuditActionEmailChange        AuditAction = "email_change"

	// AuditActionEmailVerifySend and AuditActionEmailVerify record the
	// confirmation of a sign-up address (#1869): a link asked for again, and a
	// link used. Failures carry a reason ("rate_limited", "invalid_token").
	AuditActionEmailVerifySend AuditAction = "email_verify_send"
	AuditActionEmailVerify     AuditAction = "email_verify"

	// AuditActionRegister records a sign-up refused because the address already
	// has an account (#686), and the refusals once that address is rate
	// limited. The address is in the reason, hashed.
	AuditActionRegister AuditAction = "register"

	// Session management.
	AuditActionSessionRevoke    AuditAction = "session_revoke"
	AuditActionSessionRevokeAll AuditAction = "session_revoke_all"

	// OAuth account linking — the branch where an address already belongs to a
	// different provider is a genuine security event, not just a UX dead end.
	AuditActionOAuthLink     AuditAction = "oauth_link"
	AuditActionOAuthConflict AuditAction = "oauth_conflict"
)

// AuditService handles authentication audit logging
type AuditService struct {
	repo repository.AuthAuditLogRepository
}

// NewAuditService creates a new audit service
func NewAuditService(repo repository.AuthAuditLogRepository) *AuditService {
	return &AuditService{repo: repo}
}

// LogEvent logs an authentication event
func (s *AuditService) LogEvent(ctx context.Context, userID *uuid.UUID, tenantID *uuid.UUID, action AuditAction, success bool, failureReason *string, ip, userAgent string, geoCountry *string, deviceFingerprint *string) error {
	// Every value below can come straight from a request header. PostgreSQL
	// refuses NUL, invalid UTF-8 and a value over the column, and the refused
	// row is the sign-in event itself (GHSA-85r4-9cw2-62cx): clean and bound
	// them here so every caller is covered.
	log := &domain.AuthAuditLog{
		UserID:            userID,
		TenantID:          tenantID,
		Action:            domain.SanitizeAuditText(string(action), domain.AuthAuditActionMaxLen),
		IP:                domain.SanitizeAuditText(ip, domain.AuthAuditIPMaxLen),
		UserAgent:         domain.SanitizeAuditText(userAgent, domain.AuthAuditUserAgentMaxLen),
		GeoCountry:        sanitizeGeo(geoCountry),
		Success:           success,
		FailureReason:     failureReason,
		DeviceFingerprint: sanitizeOptional(deviceFingerprint, domain.AuthAuditFingerprintMaxLen),
		CreatedAt:         time.Now(),
	}

	if err := s.repo.Create(ctx, log); err != nil {
		// Best-effort callers discard this error: log and count it here, once,
		// so no sign-in event is lost without a trace.
		monitoring.RecordAuditWriteFailure(monitoring.AuditTrailAuthLogs, monitoring.AuditSourceAuthLogin, err)
		return err
	}
	return nil
}

// sanitizeGeo keeps a country code only when it is exactly two ASCII letters;
// anything else is dropped (NULL), not truncated.
func sanitizeGeo(p *string) *string {
	if p == nil {
		return nil
	}
	cc := domain.SanitizeCountryCode(*p)
	if cc == "" {
		return nil
	}
	return &cc
}

// sanitizeOptional cleans and bounds an optional value; a value that is empty
// once cleaned is dropped (NULL).
func sanitizeOptional(p *string, maxBytes int) *string {
	if p == nil {
		return nil
	}
	v := domain.SanitizeAuditText(*p, maxBytes)
	if v == "" {
		return nil
	}
	return &v
}

// LogFiber records an authentication event from a Fiber context, capturing the
// full L7 field set: IP, User-Agent, geo country, device fingerprint, timestamp.
// userID/tenantID are passed explicitly because most auth events (login, refresh,
// OAuth/SAML callbacks) fire BEFORE any auth middleware populates the context.
func (s *AuditService) LogFiber(c *fiber.Ctx, userID, tenantID *uuid.UUID, action AuditAction, success bool, failureReason *string) error {
	// clientip.FromFiber only, never the raw X-Forwarded-For (#877). It reads the
	// forwarded address only when the peer is a trusted proxy (F-04), and then
	// from the right (GHSA-85r4-9cw2-62cx); reading the header directly let any
	// client write the IP of its choice into the trail.
	ip := clientip.FromFiber(c)
	userAgent := c.Get("User-Agent")

	var deviceFP *string
	if fp := c.Get("X-Device-Fingerprint"); fp != "" {
		deviceFP = &fp
	}

	geo := geoCountryFromCtx(c)

	return s.LogEvent(c.Context(), userID, tenantID, action, success, failureReason, ip, userAgent, geo, deviceFP)
}

// LogFromFiberContext logs an event, reading user/tenant from the request context
// (for events that fire AFTER auth middleware, e.g. logout).
func (s *AuditService) LogFromFiberContext(c *fiber.Ctx, action AuditAction, success bool, failureReason *string) error {
	var userID *uuid.UUID
	if v, ok := c.Locals("user_id").(uuid.UUID); ok && v != uuid.Nil {
		userID = &v
	} else if s, ok := c.Locals("user_id").(string); ok {
		if uid, err := uuid.Parse(s); err == nil {
			userID = &uid
		}
	}

	var tenantID *uuid.UUID
	if v, ok := c.Locals("tenant_id").(uuid.UUID); ok && v != uuid.Nil {
		tenantID = &v
	} else if s, ok := c.Locals("tenant_id").(string); ok {
		if tid, err := uuid.Parse(s); err == nil {
			tenantID = &tid
		}
	}

	return s.LogFiber(c, userID, tenantID, action, success, failureReason)
}

// geoCountryFromCtx best-effort extracts an ISO-3166 country code from common
// CDN/proxy headers (Cloudflare, standard reverse proxies). Returns nil when the
// deployment has no geo-aware edge in front of it — the column stays honestly NULL
// rather than being faked.
func geoCountryFromCtx(c *fiber.Ctx) *string {
	for _, h := range []string{"CF-IPCountry", "X-Geo-Country", "X-Country-Code", "X-AppEngine-Country"} {
		if v := c.Get(h); v != "" && v != "XX" {
			cc := v
			return &cc
		}
	}
	return nil
}
