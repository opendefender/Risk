// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func localizedApp(status int, body any) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(true)})
	app.Use(Localize())
	app.Get("/api/v1/thing", func(c *fiber.Ctx) error { return c.Status(status).JSON(body) })
	app.Get("/api/v1/automation/rules", func(c *fiber.Ctx) error { return c.Status(status).JSON(body) })
	app.Get("/api/v1/boom", func(c *fiber.Ctx) error { return errors.New("SELECT secret") })
	return app
}

func get(t *testing.T, app *fiber.App, path, lang string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	res, err := app.Test(req)
	require.NoError(t, err)
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(raw)
}

func TestLocalize_ErrorBodyInBothLanguages(t *testing.T) {
	app := localizedApp(404, fiber.Map{"error": "risk not found", "code": "x", "count": 9007199254740993})

	status, fr := get(t, app, "/api/v1/thing", "fr")
	assert.Equal(t, 404, status)
	assert.JSONEq(t, `{"error":"Risque introuvable. Actualisez la page, puis réessayez.","code":"x","count":9007199254740993}`, fr)

	_, en := get(t, app, "/api/v1/thing", "en")
	assert.Contains(t, en, `"error":"Risk not found. Reload the page and try again."`)

	_, none := get(t, app, "/api/v1/thing", "")
	assert.Contains(t, none, "Risque introuvable", "French is the default")
}

func TestLocalize_MachineCodeKeepsItsValueAndGainsAMessage(t *testing.T) {
	app := localizedApp(400, fiber.Map{"error": "validation_failed", "details": "Key: 'x'"})
	_, fr := get(t, app, "/api/v1/thing", "fr")
	assert.Contains(t, fr, `"error":"validation_failed"`)
	assert.Contains(t, fr, `"message":"Certains champs ne sont pas valides. Corrigez-les, puis réessayez."`)
}

func TestLocalize_RowsOfARefusedDocument(t *testing.T) {
	app := localizedApp(400, fiber.Map{"error": "framework document is invalid", "errors": []fiber.Map{{"field": "name", "message": "is required"}}})
	_, fr := get(t, app, "/api/v1/thing", "fr")
	assert.Contains(t, fr, "Valeur obligatoire.")
	assert.Contains(t, fr, `"field":"name"`)
}

func TestLocalize_OneSentencePerField(t *testing.T) {
	app := localizedApp(400, fiber.Map{"error": "validation_failed", "message": "Title is required.", "errors": fiber.Map{"title": "Title is required."}})
	_, fr := get(t, app, "/api/v1/thing", "fr")
	assert.JSONEq(t, `{"error":"validation_failed","message":"Titre : ce champ est obligatoire.","errors":{"title":"Titre : ce champ est obligatoire."}}`, fr)
}

// A 200 is the data of the tenant: only the keys the server itself writes are
// worded.
func TestLocalize_SuccessLeavesDataAlone(t *testing.T) {
	body := fiber.Map{"items": []fiber.Map{{"title": "risk not found", "error": "risk not found", "detail": "paused"}}}
	_, got := get(t, localizedApp(200, body), "/api/v1/thing", "fr")
	assert.Contains(t, got, `"detail":"paused"`)
	assert.Contains(t, got, `"error":"risk not found"`)

	_, got = get(t, localizedApp(200, body), "/api/v1/automation/rules", "fr")
	assert.Contains(t, got, `"detail":"en pause"`)
	assert.Contains(t, got, `"title":"risk not found"`)
}

func TestLocalize_ReturnedErrorIsWorded(t *testing.T) {
	status, got := get(t, localizedApp(200, nil), "/api/v1/boom", "fr")
	assert.Equal(t, 500, status)
	assert.Contains(t, got, "Une erreur est survenue sur le serveur.")
	assert.NotContains(t, got, "SELECT")

	status, got = get(t, localizedApp(200, nil), "/nowhere", "fr")
	assert.Equal(t, 404, status)
	assert.Contains(t, got, "n'existe pas")
}

func TestLocalize_VaryOnEveryJSONResponse(t *testing.T) {
	app := localizedApp(200, fiber.Map{"items": []string{}})
	res, err := app.Test(httptest.NewRequest("GET", "/api/v1/thing", nil))
	require.NoError(t, err)
	assert.Equal(t, "Accept-Language", res.Header.Get("Vary"))
}

func TestLocalize_LeavesADownloadAlone(t *testing.T) {
	app := fiber.New()
	app.Use(Localize())
	app.Get("/export", func(c *fiber.Ctx) error {
		c.Attachment("export.json")
		return c.JSON(fiber.Map{"message": "risk not found"})
	})
	_, got := get(t, app, "/export", "fr")
	assert.JSONEq(t, `{"message":"risk not found"}`, got)
}
