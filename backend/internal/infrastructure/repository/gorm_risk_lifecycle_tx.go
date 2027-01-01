// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"time"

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

// PendingClosure needs no lock of its own: every writer holds the risk row.
func (t riskLifecycleTx) PendingClosure(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error) {
	return firstClosure(t.tx.WithContext(ctx).
		Where("tenant_id = ? AND risk_id = ? AND status = ?", tenantID, riskID, domain.ClosurePending))
}

func (t riskLifecycleTx) SaveClosure(ctx context.Context, req *domain.RiskClosureRequest) error {
	var n int64
	db := t.tx.WithContext(ctx)
	if err := db.Model(&domain.RiskClosureRequest{}).
		Where("id = ? AND tenant_id = ?", req.ID, req.TenantID).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return db.Create(req).Error
	}
	return updateInTenant(db, req.TenantID, req)
}

func (t riskLifecycleTx) RetireClosures(ctx context.Context, tenantID, riskID uuid.UUID, at time.Time) error {
	return retireClosures(t.tx.WithContext(ctx), tenantID, []uuid.UUID{riskID}, at)
}

// retireClosures runs in the transaction that moves the risks, on every path
// that changes their lifecycle state.
func retireClosures(tx *gorm.DB, tenantID uuid.UUID, riskIDs []uuid.UUID, at time.Time) error {
	if len(riskIDs) == 0 {
		return nil
	}
	rows := func(status domain.ClosureRequestStatus) *gorm.DB {
		return tx.Model(&domain.RiskClosureRequest{}).
			Where("tenant_id = ? AND risk_id IN ? AND status = ?", tenantID, riskIDs, status)
	}
	if err := rows(domain.ClosurePending).
		Updates(map[string]interface{}{"status": domain.ClosureCancelled, "decided_at": at}).Error; err != nil {
		return err
	}
	return rows(domain.ClosureApproved).Update("status", domain.ClosureSuperseded).Error
}

func (t riskLifecycleTx) AppendAudit(ctx context.Context, e *domain.AuditEvent) error {
	return t.audit.AppendTx(ctx, t.tx, e)
}

// GormRiskClosureRepository reads closure requests (#1965). Writes go through
// RunLifecycleTx, with the risk locked.
type GormRiskClosureRepository struct{ db *gorm.DB }

func NewGormRiskClosureRepository(db *gorm.DB) *GormRiskClosureRepository {
	return &GormRiskClosureRepository{db: db}
}

// Latest returns the pending request, else the most recent one, else nil.
func (r *GormRiskClosureRepository) Latest(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error) {
	return firstClosure(r.db.WithContext(ctx).
		Where("tenant_id = ? AND risk_id = ?", tenantID, riskID).
		Order("CASE WHEN status = 'pending' THEN 0 ELSE 1 END, requested_at DESC"))
}

func firstClosure(q *gorm.DB) (*domain.RiskClosureRequest, error) {
	var rows []domain.RiskClosureRequest
	if err := q.Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
