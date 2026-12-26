// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package automation

import (
	"testing"

	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
)

func TestRiskActions_EnsureRisk_Postgres(t *testing.T) {
	systemrisktest.Postgres(t, func(db *gorm.DB) {
		scenarioOpen(t, db)
		scenarioUnusableAsset(t, db)
	})
}
