// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	riskapp "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
)

// auditTxAppender seals a trail entry on the caller's transaction
// (GormAuditChainRepository.AppendTx).
type auditTxAppender interface {
	AppendTx(ctx context.Context, tx *gorm.DB, e *domain.AuditEvent) error
}

// RunLifecycleTx runs a lifecycle change and its trail entry in one transaction
// (#1516). It satisfies application/risk.LifecycleTxRunner.
func RunLifecycleTx(db *gorm.DB, audit auditTxAppender) riskapp.LifecycleTxRunner {
	return func(ctx context.Context, fn func(tx riskapp.LifecycleTx) error) error {
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return fn(riskLifecycleTx{tx: tx, audit: audit})
		})
	}
}

type riskLifecycleTx struct {
	tx    *gorm.DB
	audit auditTxAppender
}

// GetForUpdate is GetByID with the row locked until the transaction ends.
func (t riskLifecycleTx) GetForUpdate(ctx context.Context, riskID, tenantID uuid.UUID) (*domain.Risk, error) {
	if tenantID == uuid.Nil {
		return nil, nil
	}
	db := t.tx.WithContext(ctx)
	if db.Dialector.Name() != "sqlite" {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	return readRisk(db, riskID, tenantID)
}

// Update writes the risk row alone: saving its preloaded associations would
// upsert rows the change never touched, and lock them.
func (t riskLifecycleTx) Update(ctx context.Context, r *domain.Risk) error {
	return updateInTenant(t.tx.WithContext(ctx).Omit(clause.Associations), r.TenantID, r)
}

func (t riskLifecycleTx) AppendAudit(ctx context.Context, e *domain.AuditEvent) error {
	return t.audit.AppendTx(ctx, t.tx, e)
}
