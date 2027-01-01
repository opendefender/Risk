// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAgree(t *testing.T) {
	assert.Equal(t, "1 risque actif", Agree(FR, "%d risque(s) actif(s)", 1))
	assert.Equal(t, "3 risques actifs", Agree(FR, "%d risque(s) actif(s)", 3))
	assert.Equal(t, "0 risque", Agree(FR, "%d risque(s)", 0))
	assert.Equal(t, "0 risks", Agree(EN, "%d risk(s)", 0))
	assert.Equal(t, "1 critique, 2 élevés, 50 %", Agree(FR, "%d critique(s), %d élevé(s), %.0f %%", 1, 2, 50.0))
	assert.Equal(t, "2 gaps in Site(s)", Agree(EN, "%d gap(s) in %s", 2, "Site(s)"), "a typed (s) stays")
}

func TestAgree_InNotices(t *testing.T) {
	const src = "Preuve à renouveler sous 1 jour(s) : Plan(s) du site"
	assert.Equal(t, "Preuve à renouveler sous 1 jour : Plan(s) du site", TranslateText(FR, src))
	assert.Equal(t, "Evidence to renew within 1 day: Plan(s) du site", TranslateText(EN, src))
	assert.Equal(t, "Evidence to renew within 7 days: Bail", TranslateText(EN, "Preuve à renouveler sous 7 jour(s) : Bail"))
	const scan = "Nessus found 1 assets and 2 findings. Review and import from the Scan Preview (expires in 48h)."
	assert.Contains(t, TranslateText(FR, scan), "1 actif et 2 résultats")
	assert.Contains(t, TranslateText(EN, scan), "1 asset and 2 findings")
}
