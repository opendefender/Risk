// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func patchRisk(t *testing.T, app *fiber.App, id, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/risks/"+id, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var out map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	return resp.StatusCode, out
}

// What an undo sends back must be stored as sent: a zero, an empty scenario and
// a null date are values, not "leave unchanged" (#1966).
func TestUpdateRisk_StoresZeroEmptyAndNull(t *testing.T) {
	app := setupAppWithDB(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/risks",
		bytes.NewBufferString(`{"title":"Fuite","description":"d","impact":3,"probability":0.4}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	id := created["id"].(string)

	code, out := patchRisk(t, app, id, `{"next_review_at":"2027-03-01T12:00:00Z"}`)
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, out["next_review_at"], "2027-03-01")
	require.Equal(t, "d", out["description"], "an absent field is left alone")
	require.EqualValues(t, 3, out["impact"])

	code, out = patchRisk(t, app, id, `{"probability":0,"impact":0,"description":"","next_review_at":null}`)
	require.Equal(t, http.StatusOK, code)
	require.EqualValues(t, 0, out["probability"])
	require.EqualValues(t, 0, out["impact"])
	require.Equal(t, "", out["description"])
	require.Nil(t, out["next_review_at"])

	code, _ = patchRisk(t, app, id, `{"next_review_at":"tomorrow"}`)
	require.Equal(t, http.StatusBadRequest, code)
	code, _ = patchRisk(t, app, id, `{"probability":1.5}`)
	require.Equal(t, http.StatusBadRequest, code)
}
