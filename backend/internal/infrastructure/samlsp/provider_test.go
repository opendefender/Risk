// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial

package samlsp

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/crewjam/saml"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/infrastructure/samlsp/samltest"
)

const mailClaim = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"

func newProvider(t *testing.T, idp *samltest.IDP, edit ...func(*Config)) *Provider {
	t.Helper()
	cfg := Config{IDPMetadataFile: idp.MetadataFile(), EntityID: samltest.EntityID, ACSURL: samltest.ACSURL}
	for _, e := range edit {
		e(&cfg)
	}
	p, err := New(cfg)
	require.NoError(t, err)
	return p
}

// signIn starts a flow and has the identity provider answer it.
func signIn(t *testing.T, p *Provider, idp *samltest.IDP, r samltest.Reply) (response, requestID string) {
	t.Helper()
	target, id, err := p.Start("state-1")
	require.NoError(t, err)
	md, err := p.Metadata()
	require.NoError(t, err)
	r.Metadata, r.Redirect = md, target
	return idp.Respond(r), id
}

func ada() samltest.Reply {
	return samltest.Reply{NameID: "u-1001", Attributes: map[string][]string{mailClaim: {"ada@acme.com"}, "displayName": {"Ada Lovelace"}}}
}

func TestVerify_Success(t *testing.T) {
	idp := samltest.New(t)
	p := newProvider(t, idp)
	response, id := signIn(t, p, idp, ada())

	got, err := p.Verify(response, id)

	require.NoError(t, err)
	require.Equal(t, "ada@acme.com", got.Email)
	require.Equal(t, "Ada Lovelace", got.Name)
	require.Len(t, got.Subject, 64)

	// The next sign-in of the same person is the same subject.
	response, id = signIn(t, p, idp, ada())
	again, err := p.Verify(response, id)
	require.NoError(t, err)
	require.Equal(t, got.Subject, again.Subject)
}

// Providers sign the response, the assertion or both. One signature is enough,
// and what it covers cannot be changed.
func TestVerify_OneSignatureIsEnough(t *testing.T) {
	for _, element := range []string{"Response", "Assertion"} {
		t.Run(element, func(t *testing.T) {
			idp := samltest.New(t)
			p := newProvider(t, idp)
			reply := ada()
			reply.SignOnly = element
			response, id := signIn(t, p, idp, reply)
			raw, err := base64.StdEncoding.DecodeString(response)
			require.NoError(t, err)
			require.Equal(t, 1, bytes.Count(raw, []byte("<ds:SignatureValue")))
			got, err := p.Verify(response, id)
			require.NoError(t, err)
			require.Equal(t, "ada@acme.com", got.Email)

			reply.Tamper = func(b []byte) []byte {
				return bytes.ReplaceAll(b, []byte("ada@acme.com"), []byte("eve@acme.com"))
			}
			response, id = signIn(t, p, idp, reply)
			_, err = p.Verify(response, id)
			require.ErrorIs(t, err, saml.ErrInvalidSignature)
		})
	}
}

// Every response here differs from a good one in one way only.
func TestVerify_Unauthorized(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	cases := map[string]struct {
		edit func(*samltest.Reply)
		want error
	}{
		"unsigned": {func(r *samltest.Reply) { r.Unsigned = true }, nil},
		"tampered address": {func(r *samltest.Reply) {
			r.Tamper = func(b []byte) []byte {
				return bytes.ReplaceAll(b, []byte("ada@acme.com"), []byte("eve@acme.com"))
			}
		}, saml.ErrInvalidSignature},
		"tampered subject": {func(r *samltest.Reply) {
			r.Tamper = func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("u-1001"), []byte("u-1002")) }
		}, saml.ErrInvalidSignature},
		"signed with SHA-1": {func(r *samltest.Reply) { r.SHA1 = true }, saml.ErrInvalidSignature},
		"other audience": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) {
				a.Conditions.AudienceRestrictions[0].Audience.Value = "https://other.example.com"
			}
		}, nil},
		"no audience": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) { a.Conditions.AudienceRestrictions = nil }
		}, nil},
		"expired": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) {
				a.Conditions.NotOnOrAfter = past
				a.Subject.SubjectConfirmations[0].SubjectConfirmationData.NotOnOrAfter = past
			}
		}, saml.ErrExpired},
		"not valid yet": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) { a.Conditions.NotBefore = time.Now().Add(time.Hour) }
		}, nil},
		"other issuer": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) { a.Issuer.Value = "https://evil.example.com" }
		}, saml.ErrIssuerMismatch},
		"other recipient": {func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) {
				a.Subject.SubjectConfirmations[0].SubjectConfirmationData.Recipient = "https://other.example.com/acs"
			}
		}, nil},
		"transient NameID": {func(r *samltest.Reply) { r.NameIDFormat = string(saml.TransientNameIDFormat) }, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			idp := samltest.New(t)
			p := newProvider(t, idp)
			reply := ada()
			tc.edit(&reply)
			response, id := signIn(t, p, idp, reply)

			got, err := p.Verify(response, id)

			require.Nil(t, got)
			require.ErrorIs(t, err, ErrRejected)
			if tc.want != nil {
				require.ErrorIs(t, err, tc.want)
			}
		})
	}
}

// The refusal above is about the signature, and not about something else the
// test provider got wrong.
func TestVerify_UnsignedIsRefusedForItsSignature(t *testing.T) {
	idp := samltest.New(t)
	p := newProvider(t, idp)
	reply := ada()
	reply.Unsigned = true
	response, id := signIn(t, p, idp, reply)
	_, err := p.Verify(response, id)
	require.ErrorContains(t, err, "signature element not present")
}

func TestVerify_RefusesAnotherProvidersSignature(t *testing.T) {
	idp, impostor := samltest.New(t), samltest.New(t) // same names, other key
	p := newProvider(t, idp)
	response, id := signIn(t, p, impostor, ada())
	_, err := p.Verify(response, id)
	require.ErrorIs(t, err, saml.ErrInvalidSignature)
}

func TestVerify_NotFound_ResponseToAnotherRequest(t *testing.T) {
	idp := samltest.New(t)
	p := newProvider(t, idp)
	response, _ := signIn(t, p, idp, ada())
	_, other, err := p.Start("state-2")
	require.NoError(t, err)

	_, err = p.Verify(response, other)
	require.ErrorIs(t, err, saml.ErrRequestIDMismatch)
	_, err = p.Verify(response, "")
	require.ErrorIs(t, err, ErrRejected)
}

func TestVerify_RefusesAReplay(t *testing.T) {
	idp := samltest.New(t)
	p := newProvider(t, idp)
	response, id := signIn(t, p, idp, ada())
	_, err := p.Verify(response, id)
	require.NoError(t, err)
	_, err = p.Verify(response, id)
	require.ErrorIs(t, err, saml.ErrAssertionReplayed)
}

func TestVerify_RefusesWhatIsNotAResponse(t *testing.T) {
	p := newProvider(t, samltest.New(t))
	for _, in := range []string{"", "%%%", "PGE+", string(bytes.Repeat([]byte("A"), maxResponseLen+4))} {
		_, err := p.Verify(in, "id-1")
		require.ErrorIs(t, err, ErrRejected)
	}
}

func TestVerify_Address(t *testing.T) {
	emailFormat := string(saml.EmailAddressNameIDFormat)
	cases := map[string]struct {
		attribute string
		reply     samltest.Reply
		want      string
	}{
		"email-format NameID":              {"", samltest.Reply{NameID: "Ada@Acme.com", NameIDFormat: emailFormat}, "ada@acme.com"},
		"persistent NameID is no address":  {"", samltest.Reply{NameID: "ada@acme.com"}, ""},
		"configured attribute":             {"work", samltest.Reply{NameID: "u", Attributes: map[string][]string{"work": {"w@acme.com"}, "mail": {"m@acme.com"}}}, "w@acme.com"},
		"configured attribute is missing":  {"work", samltest.Reply{NameID: "a@acme.com", NameIDFormat: emailFormat}, ""},
		"several addresses mean no answer": {"", samltest.Reply{NameID: "u", Attributes: map[string][]string{"mail": {"a@acme.com", "b@acme.com"}}}, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			idp := samltest.New(t)
			p := newProvider(t, idp, func(c *Config) { c.EmailAttribute = tc.attribute })
			response, id := signIn(t, p, idp, tc.reply)
			got, err := p.Verify(response, id)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.Email)
		})
	}
}

func TestMetadata_AsksForSignedAssertions(t *testing.T) {
	md, err := newProvider(t, samltest.New(t)).Metadata()
	require.NoError(t, err)
	require.Contains(t, string(md), `WantAssertionsSigned="true"`)
	require.Contains(t, string(md), samltest.EntityID)
	require.Contains(t, string(md), samltest.ACSURL)
	require.NotContains(t, string(md), "HTTP-Artifact")
}

// An expired certificate does not stop the boot, and does not let anyone in.
func TestVerify_RefusesAnExpiredCertificate(t *testing.T) {
	idp := samltest.NewExpired(t)
	p := newProvider(t, idp)
	response, id := signIn(t, p, idp, ada())
	_, err := p.Verify(response, id)
	require.ErrorIs(t, err, saml.ErrInvalidSignature)
}

func TestNew_ConfigurationIsAllOrNothing(t *testing.T) {
	good := Config{IDPMetadataFile: samltest.New(t).MetadataFile(), EntityID: samltest.EntityID, ACSURL: samltest.ACSURL}

	p, err := New(Config{EntityID: samltest.EntityID, ACSURL: samltest.ACSURL})
	require.NoError(t, err)
	require.Nil(t, p, "SAML is off without the identity provider's metadata")

	raw, err := os.ReadFile(good.IDPMetadataFile)
	require.NoError(t, err)
	file := func(content []byte) string {
		path := filepath.Join(t.TempDir(), "idp.xml")
		require.NoError(t, os.WriteFile(path, content, 0o600))
		return path
	}
	for name, edit := range map[string]func(*Config){
		"no entity ID":   func(c *Config) { c.EntityID = "" },
		"no ACS":         func(c *Config) { c.ACSURL = "" },
		"plain http ACS": func(c *Config) { c.ACSURL = "http://risk.example.com/acs" },
		"missing file":   func(c *Config) { c.IDPMetadataFile += ".nope" },
		"not metadata":   func(c *Config) { c.IDPMetadataFile = file([]byte("<html/>")) },
		"no certificate": func(c *Config) {
			c.IDPMetadataFile = file(bytes.ReplaceAll(raw, []byte("X509Certificate"), []byte("Other")))
		},
		"unreadable certificate": func(c *Config) {
			c.IDPMetadataFile = file(regexp.MustCompile(`(X509Certificate[^>]*>)[^<]+`).ReplaceAll(raw, []byte("${1}bm90IGEgY2VydGlmaWNhdGU=")))
		},
		"plain http sign-in": func(c *Config) {
			c.IDPMetadataFile = file(bytes.ReplaceAll(raw, []byte("https://idp"), []byte("http://idp")))
		},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := good
			edit(&cfg)
			_, err := New(cfg)
			require.Error(t, err)
		})
	}
}
