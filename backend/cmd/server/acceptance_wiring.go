// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"context"
	"strings"

	"github.com/google/uuid"

	riskapp "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
)

// acceptanceParties answers who may sign the acceptance of a risk (#1985). Both
// repositories filter on the tenant.
type acceptanceParties struct {
	risks   domain.RiskRepository
	members domain.MembershipRepository
}

func (a acceptanceParties) Risk(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.Risk, error) {
	return a.risks.GetByID(ctx, riskID, tenantID)
}

func (a acceptanceParties) Members(ctx context.Context, tenantID uuid.UUID) ([]domain.AcceptanceMember, error) {
	const pageSize = 200
	var out []domain.AcceptanceMember
	for offset := 0; ; {
		rows, total, err := a.members.ListMembers(ctx, tenantID, domain.MemberQuery{
			Status: domain.MembershipActive, Limit: pageSize, Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		for i := range rows {
			m := &rows[i]
			if !m.IsActive || m.EffectiveStatus() != domain.MembershipActive {
				continue
			}
			member := domain.AcceptanceMember{UserID: m.UserID, IsAdmin: m.IsAdmin(), Roles: []string{string(m.Role)}}
			if m.BusinessRole != "" {
				member.Roles = append(member.Roles, string(m.BusinessRole))
			}
			if m.User != nil {
				if member.Name = strings.TrimSpace(m.User.FullName); member.Name == "" {
					member.Name = m.User.Email
				}
			}
			out = append(out, member)
		}
		if offset += len(rows); len(rows) == 0 || int64(offset) >= total {
			return out, nil
		}
	}
}

// acceptanceApplier runs the ordinary lifecycle transition, with its guards and
// its trail entry, on behalf of the last approver.
type acceptanceApplier struct {
	transitions *riskapp.TransitionRiskStateUseCase
}

func (a acceptanceApplier) ApplyAcceptance(ctx context.Context, tenantID, riskID, actor uuid.UUID) error {
	var origin domain.AuditOrigin
	if who, ok := audittrail.ActorFromContext(ctx); ok {
		origin.IPAddress, origin.UserAgent, origin.RequestID = who.IPAddress, who.UserAgent, who.RequestID
	}
	_, err := a.transitions.Execute(ctx, tenantID, riskID, riskapp.TransitionRiskStateInput{
		To: domain.StateResidualAccepted, Actor: actor, Origin: origin,
	})
	return err
}
