// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package board

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"

	"github.com/opendefender/openrisk/internal/domain"
)

// fakeBoardRepo is a tenant-scoped in-memory BoardReportRepository: GetByID
// answers (nil, nil) for a report of another tenant, as the GORM one does.
type fakeBoardRepo struct {
	reports map[uuid.UUID]*domain.BoardReport
	gets    int
	updates int
	// beforeUpdate runs between the use case's read and its write, to
	// interleave a concurrent request.
	beforeUpdate func()
}

func (f *fakeBoardRepo) Create(_ context.Context, r *domain.BoardReport) error {
	f.reports[r.ID] = r
	return nil
}

func (f *fakeBoardRepo) GetByID(_ context.Context, id, tenantID uuid.UUID) (*domain.BoardReport, error) {
	f.gets++
	r, ok := f.reports[id]
	if !ok || r.TenantID != tenantID {
		return nil, nil
	}
	cp := *r
	return &cp, nil
}

func (f *fakeBoardRepo) List(_ context.Context, tenantID uuid.UUID) ([]domain.BoardReport, error) {
	return nil, nil
}

// Update writes only a stored draft, as the GORM repository does.
func (f *fakeBoardRepo) Update(_ context.Context, r *domain.BoardReport) error {
	if f.beforeUpdate != nil {
		hook := f.beforeUpdate
		f.beforeUpdate = nil
		hook()
	}
	if stored, ok := f.reports[r.ID]; ok && stored.Status != domain.BoardReportDraft {
		return &domain.AppError{Err: domain.ErrConflict, Message: "board report is no longer a draft", Code: 409}
	}
	f.updates++
	cp := *r
	f.reports[r.ID] = &cp
	return nil
}

func (f *fakeBoardRepo) Delete(_ context.Context, id, tenantID uuid.UUID) error { return nil }

type fakeUsers map[uuid.UUID]*domain.User

func (f fakeUsers) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	return f[id], nil
}

var approvalTime = time.Date(2026, 12, 28, 15, 4, 0, 0, time.UTC)

func approveFixture() (*ApproveBoardReportUseCase, *fakeBoardRepo, uuid.UUID, uuid.UUID, uuid.UUID) {
	tenant, reportID, approver := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeBoardRepo{reports: map[uuid.UUID]*domain.BoardReport{
		reportID: {ID: reportID, TenantID: tenant, Status: domain.BoardReportDraft, PeriodLabel: "décembre 2026",
			ExposureSnapshot: datatypes.JSON(`{"quantified_risks":0,"total_risks":3}`)},
	}}
	users := fakeUsers{approver: {ID: approver, FullName: "Awa Ndiaye", Email: "awa@example.test"}}
	uc := NewApproveBoardReportUseCase(repo, users)
	uc.now = func() time.Time { return approvalTime }
	return uc, repo, tenant, reportID, approver
}

func TestApproveBoardReport_Success(t *testing.T) {
	uc, repo, tenant, reportID, approver := approveFixture()

	got, err := uc.Execute(context.Background(), tenant, reportID, approver)
	require.NoError(t, err)

	assert.Equal(t, domain.BoardReportApproved, got.Status)
	require.NotNil(t, got.ApprovedBy)
	assert.Equal(t, approver, *got.ApprovedBy)
	assert.Equal(t, "Awa Ndiaye", got.ApprovedByName, "the approver's name is frozen on the report")
	require.NotNil(t, got.ApprovedAt)
	assert.True(t, got.ApprovedAt.Equal(approvalTime))

	stored := repo.reports[reportID]
	assert.Equal(t, domain.BoardReportApproved, stored.Status)
	assert.Equal(t, "Awa Ndiaye", stored.ApprovedByName)
	assert.Equal(t, 1, repo.updates)
}

func TestApproveBoardReport_SuccessFallsBackToEmail(t *testing.T) {
	uc, _, tenant, reportID, approver := approveFixture()
	uc.users = fakeUsers{approver: {ID: approver, Email: "awa@example.test"}}

	got, err := uc.Execute(context.Background(), tenant, reportID, approver)
	require.NoError(t, err)
	assert.Equal(t, "awa@example.test", got.ApprovedByName)
}

func TestApproveBoardReport_SuccessWithoutResolvableNameStillApproves(t *testing.T) {
	uc, _, tenant, reportID, approver := approveFixture()
	uc.users = fakeUsers{}

	got, err := uc.Execute(context.Background(), tenant, reportID, approver)
	require.NoError(t, err)
	assert.Equal(t, domain.BoardReportApproved, got.Status)
	assert.Empty(t, got.ApprovedByName)
	require.NotNil(t, got.ApprovedBy)
}

func TestApproveBoardReport_IdempotentKeepsFirstApprover(t *testing.T) {
	uc, repo, tenant, reportID, approver := approveFixture()
	_, err := uc.Execute(context.Background(), tenant, reportID, approver)
	require.NoError(t, err)

	second := uuid.New()
	uc.users = fakeUsers{second: {ID: second, FullName: "Someone Else"}}
	uc.now = func() time.Time { return approvalTime.Add(time.Hour) }

	got, err := uc.Execute(context.Background(), tenant, reportID, second)
	require.NoError(t, err)
	assert.Equal(t, approver, *got.ApprovedBy)
	assert.Equal(t, "Awa Ndiaye", got.ApprovedByName)
	assert.True(t, got.ApprovedAt.Equal(approvalTime))
	assert.Equal(t, 1, repo.updates, "a second approval writes nothing")
}

func TestApproveBoardReport_FormerMethodIsRefused(t *testing.T) {
	uc, repo, tenant, reportID, approver := approveFixture()
	repo.reports[reportID].ExposureSnapshot = nil
	_, err := uc.Execute(context.Background(), tenant, reportID, approver)
	require.ErrorIs(t, err, domain.ErrValidation, "its text may quote an amount nobody entered")
	assert.Equal(t, domain.BoardReportDraft, repo.reports[reportID].Status)
}

func TestApproveBoardReport_NotFound(t *testing.T) {
	uc, repo, _, reportID, approver := approveFixture()

	// Another tenant's report answers exactly like a missing one.
	_, err := uc.Execute(context.Background(), uuid.New(), reportID, approver)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotFound))

	_, err = uc.Execute(context.Background(), repo.reports[reportID].TenantID, uuid.New(), approver)
	assert.True(t, errors.Is(err, domain.ErrNotFound))

	assert.Equal(t, domain.BoardReportDraft, repo.reports[reportID].Status)
	assert.Zero(t, repo.updates)
}

func TestApproveBoardReport_Unauthorized(t *testing.T) {
	for name, tc := range map[string]struct{ tenant, user bool }{
		"no tenant": {tenant: false, user: true},
		"no user":   {tenant: true, user: false},
	} {
		t.Run(name, func(t *testing.T) {
			uc, repo, tenant, reportID, approver := approveFixture()
			if !tc.tenant {
				tenant = uuid.Nil
			}
			if !tc.user {
				approver = uuid.Nil
			}
			_, err := uc.Execute(context.Background(), tenant, reportID, approver)
			require.Error(t, err)
			assert.True(t, errors.Is(err, domain.ErrUnauthorized))
			assert.Zero(t, repo.gets, "nothing is read for an anonymous caller")
			assert.Zero(t, repo.updates)
		})
	}
}

func TestApproveBoardReport_ConcurrentApprovalKeepsFirst(t *testing.T) {
	uc, repo, tenant, reportID, _ := approveFixture()
	first, second := uuid.New(), uuid.New()
	uc.users = fakeUsers{
		first:  {ID: first, FullName: "Premier Approbateur"},
		second: {ID: second, FullName: "Second Approbateur"},
	}
	// The first approval lands after the second request has read the draft.
	repo.beforeUpdate = func() {
		stored := repo.reports[reportID]
		stored.Status = domain.BoardReportApproved
		stored.ApprovedBy = &first
		stored.ApprovedByName = "Premier Approbateur"
		at := approvalTime.Add(-time.Minute)
		stored.ApprovedAt = &at
	}

	got, err := uc.Execute(context.Background(), tenant, reportID, second)
	require.NoError(t, err, "losing the race is not an error: the report is approved")
	assert.Equal(t, first, *got.ApprovedBy)
	assert.Equal(t, "Premier Approbateur", got.ApprovedByName)
	assert.Equal(t, "Premier Approbateur", repo.reports[reportID].ApprovedByName)
	assert.Zero(t, repo.updates, "the second write never lands")
}

func TestUpdateBoardReport_ConflictAfterConcurrentApproval(t *testing.T) {
	_, repo, tenant, reportID, approver := approveFixture()
	uc := NewUpdateBoardReportUseCase(repo)
	repo.beforeUpdate = func() {
		repo.reports[reportID].Status = domain.BoardReportApproved
		repo.reports[reportID].ApprovedBy = &approver
	}
	summary := "edited after the read"
	_, err := uc.Execute(context.Background(), tenant, reportID, UpdateBoardReportInput{ExecutiveSummary: &summary})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrConflict))
	assert.Equal(t, domain.BoardReportApproved, repo.reports[reportID].Status, "an edit never reverts an approval")
}
