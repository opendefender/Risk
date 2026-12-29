// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial

package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

// #1863: the sign-in screen shows only the providers this deployment can use.

func providersOf(t *testing.T) []string {
	t.Helper()
	app := fiber.New()
	app.Get("/auth/oauth2/providers", OAuth2Providers)
	resp, err := app.Test(httptest.NewRequest("GET", "/auth/oauth2/providers", nil))
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	var body struct {
		Providers []string `json:"providers"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.NotNil(t, body.Providers, "an empty list, never null, so the screen can map over it")
	return body.Providers
}

func withOAuthConfig(t *testing.T, cfg *OAuth2Config) {
	t.Helper()
	prev := oauth2Config
	oauth2Config = cfg
	t.Cleanup(func() { oauth2Config = prev })
}

func TestOAuth2Providers_NoneConfigured(t *testing.T) {
	withOAuthConfig(t, &OAuth2Config{GoogleConfig: &oauth2.Config{}, GitHubConfig: &oauth2.Config{}, AzureConfig: &oauth2.Config{}})
	require.Empty(t, providersOf(t))
}

func TestOAuth2Providers_OnlyThoseWithIDAndSecret(t *testing.T) {
	withOAuthConfig(t, &OAuth2Config{
		GoogleConfig: &oauth2.Config{ClientID: "g", ClientSecret: "s"},
		GitHubConfig: &oauth2.Config{ClientID: "gh"}, // no secret: the exchange would fail
		AzureConfig:  &oauth2.Config{ClientSecret: "s"},
	})
	require.Equal(t, []string{"google"}, providersOf(t))
}

func TestOAuth2Providers_MicrosoftWithoutATenantIsNotListed(t *testing.T) {
	t.Setenv("OAUTH2_AZURE_CLIENT_ID", "client-id")
	t.Setenv("OAUTH2_AZURE_CLIENT_SECRET", "secret")
	t.Setenv("OAUTH2_AZURE_TENANT_ID", "common")
	withOAuthConfig(t, &OAuth2Config{GoogleConfig: &oauth2.Config{}, GitHubConfig: &oauth2.Config{}, AzureConfig: azureConfig("https://app.test/cb")})
	require.Empty(t, providersOf(t))
}

func TestOAuth2Providers_Uninitialised(t *testing.T) {
	withOAuthConfig(t, nil)
	require.Empty(t, providersOf(t))
}
