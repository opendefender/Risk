// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/pkg/validation"
)

// The summary is the first refused field of the form, on every request (#1980).
func TestBadValidation_SummaryIsTheFirstField(t *testing.T) {
	app := fiber.New()
	app.Post("/", func(c *fiber.Ctx) error {
		return badValidation(c, validation.GetValidator().Struct(new(CreateRiskInput)))
	})
	for range 20 {
		res, err := app.Test(httptest.NewRequest("POST", "/", nil))
		require.NoError(t, err)
		var body struct {
			Message string            `json:"message"`
			Errors  map[string]string `json:"errors"`
		}
		require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
		require.Equal(t, 400, res.StatusCode)
		require.Len(t, body.Errors, 3)
		require.Equal(t, "Title is required.", body.Message)
	}
}
