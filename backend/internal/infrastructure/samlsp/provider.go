// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

// Package samlsp is the SAML 2.0 service provider (#1045, ADR 0018).
//
// Every check on a response is made by github.com/crewjam/saml. This package
// configures it strictly and turns a verified assertion into an identity; it
// never reads a value out of XML that has not been verified.
package samlsp

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/crewjam/saml"
	crewsamlsp "github.com/crewjam/saml/samlsp"
	"github.com/rs/zerolog/log"

	"github.com/opendefender/openrisk/internal/domain"
)

// ErrRejected is returned for any response that did not pass verification. The
// wrapped error says which check failed; it is for the log, not for the user.
var ErrRejected = errors.New("saml response rejected")

// maxResponseLen bounds the base64 text that is decoded and parsed. A real
// response is around 10 KB; one listing hundreds of groups still fits.
const maxResponseLen = 128 << 10

// Config is what the operator sets.
type Config struct {
	// IDPMetadataFile is the identity provider's metadata, a local XML file.
	// Empty means SAML is off.
	IDPMetadataFile string
	EntityID        string
	ACSURL          string
	// EmailAttribute names the attribute that holds the address. Empty means
	// the usual names, then an email-format NameID.
	EmailAttribute string
}

// ConfigFromEnv reads the SAML2_* variables.
func ConfigFromEnv() Config {
	get := func(k string) string { return strings.TrimSpace(os.Getenv(k)) }
	return Config{
		IDPMetadataFile: get("SAML2_IDP_METADATA_FILE"),
		EntityID:        get("SAML2_SP_ENTITY_ID"),
		ACSURL:          get("SAML2_ACS_URL"),
		EmailAttribute:  get("SAML2_EMAIL_ATTRIBUTE"),
	}
}

// Provider is a configured service provider, tied to one identity provider.
type Provider struct {
	sp             saml.ServiceProvider
	emailAttribute string
}

// Identity is what a verified assertion says about the person.
type Identity struct {
	// Subject identifies the person at this identity provider. It is derived
	// from the provider's entity ID too, so the same NameID at another provider
	// is another subject.
	Subject string
	Email   string
	Name    string
}

// New builds the provider, or returns nil and no error when SAML is off.
// Any other incomplete or unsafe configuration is an error: the caller stops the
// boot rather than run with a sign-in method that cannot work.
func New(cfg Config) (*Provider, error) {
	if cfg.IDPMetadataFile == "" {
		return nil, nil
	}
	if cfg.EntityID == "" || cfg.ACSURL == "" {
		return nil, errors.New("SAML2_IDP_METADATA_FILE is set: SAML2_SP_ENTITY_ID and SAML2_ACS_URL are required")
	}
	acs, err := url.Parse(cfg.ACSURL)
	if err != nil || !isSafeURL(acs) {
		return nil, fmt.Errorf("SAML2_ACS_URL: %q is not an https URL", cfg.ACSURL)
	}
	raw, err := os.ReadFile(cfg.IDPMetadataFile)
	if err != nil {
		return nil, fmt.Errorf("SAML2_IDP_METADATA_FILE: %w", err)
	}
	idp, err := crewsamlsp.ParseMetadata(raw)
	if err != nil {
		return nil, fmt.Errorf("SAML2_IDP_METADATA_FILE: not identity provider metadata: %w", err)
	}
	if idp.EntityID == "" {
		return nil, errors.New("SAML2_IDP_METADATA_FILE: the metadata has no entity ID")
	}
	if err := checkSigningCertificates(idp, time.Now()); err != nil {
		return nil, fmt.Errorf("SAML2_IDP_METADATA_FILE: %w", err)
	}

	p := &Provider{
		emailAttribute: cfg.EmailAttribute,
		sp: saml.ServiceProvider{
			EntityID:    cfg.EntityID,
			AcsURL:      *acs,
			IDPMetadata: idp,
			// The library asks for a transient NameID by default, which changes at
			// every sign-in. Unspecified leaves the choice to the provider.
			AuthnNameIDFormat:                saml.UnspecifiedNameIDFormat,
			AssertionConsumerServiceBindings: []string{saml.HTTPPostBinding},
			MetadataOmitValidUntil:           true,
			AllowIDPInitiated:                false,
			RejectSHA1Signatures:             true,
			RejectUnknownConditions:          true,
			ReplayCache:                      newReplayCache(),
		},
	}
	sso, err := url.Parse(p.sp.GetSSOBindingLocation(saml.HTTPRedirectBinding))
	if err != nil || !isSafeURL(sso) {
		return nil, errors.New("SAML2_IDP_METADATA_FILE: the metadata has no https sign-in address for the HTTP-Redirect binding")
	}
	return p, nil
}

// isSafeURL accepts https anywhere, and http on the local machine only.
func isSafeURL(u *url.URL) bool {
	switch u.Scheme {
	case "https":
		return u.Host != ""
	case "http":
		return u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	}
	return false
}

// checkSigningCertificates refuses certificates no sign-in could be verified
// with. The library reads them only when a response arrives, and one it cannot
// read makes it refuse every response.
//
// Certificates that are all out of date are only reported: SAML sign-ins are
// refused then, but time passing must not keep the whole product, and password
// sign-in with it, from restarting.
func checkSigningCertificates(idp *saml.EntityDescriptor, now time.Time) error {
	found, valid := false, false
	for _, role := range idp.IDPSSODescriptors {
		for _, key := range role.KeyDescriptors {
			if key.Use != "" && key.Use != "signing" {
				continue
			}
			for _, c := range key.KeyInfo.X509Data.X509Certificates {
				der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(c.Data), ""))
				if err != nil {
					return fmt.Errorf("a signing certificate is not base64: %w", err)
				}
				cert, err := x509.ParseCertificate(der)
				if err != nil {
					return fmt.Errorf("a signing certificate cannot be read: %w", err)
				}
				found = true
				if !now.Before(cert.NotBefore) && !now.After(cert.NotAfter) {
					valid = true
				}
			}
		}
	}
	if !found {
		return errors.New("the metadata has no signing certificate")
	}
	if !valid {
		log.Error().Msg("saml: no signing certificate of the identity provider is valid today, so SAML sign-ins will be refused: replace SAML2_IDP_METADATA_FILE")
	}
	return nil
}

// ACSPath is the path the identity provider posts back to.
func (p *Provider) ACSPath() string {
	if p.sp.AcsURL.Path == "" {
		return "/"
	}
	return p.sp.AcsURL.Path
}

// Start returns the address to send the browser to, and the request ID the
// response must answer.
func (p *Provider) Start(relayState string) (redirect, requestID string, err error) {
	req, err := p.sp.MakeAuthenticationRequest(
		p.sp.GetSSOBindingLocation(saml.HTTPRedirectBinding), saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", "", fmt.Errorf("could not build the SAML request: %w", err)
	}
	u, err := req.Redirect(relayState, &p.sp)
	if err != nil {
		return "", "", fmt.Errorf("could not build the SAML redirect: %w", err)
	}
	return u.String(), req.ID, nil
}

// Verify checks a posted SAMLResponse against the request it must answer.
//
// The library checks the signature (on the response or on the assertion), the
// issuer, the audience, the destination and recipient, the validity window,
// InResponseTo, and that the assertion was not used before.
func (p *Provider) Verify(encoded, requestID string) (*Identity, error) {
	if encoded == "" || len(encoded) > maxResponseLen {
		return nil, fmt.Errorf("%w: missing or oversized", ErrRejected)
	}
	if requestID == "" {
		return nil, fmt.Errorf("%w: no request to answer", ErrRejected)
	}
	// Some providers wrap the base64 text over several lines.
	raw, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(encoded), ""))
	if err != nil {
		return nil, fmt.Errorf("%w: not base64", ErrRejected)
	}
	assertion, err := p.sp.ParseXMLResponse(raw, []string{requestID}, p.sp.AcsURL)
	if err != nil {
		// Error() of the library's error is a fixed text; the reason is inside.
		var invalid *saml.InvalidResponseError
		if errors.As(err, &invalid) && invalid.PrivateErr != nil {
			err = invalid.PrivateErr
		}
		return nil, fmt.Errorf("%w: %w", ErrRejected, err)
	}
	return p.identity(assertion)
}

func (p *Provider) identity(a *saml.Assertion) (*Identity, error) {
	if a.Subject == nil || a.Subject.NameID == nil || strings.TrimSpace(a.Subject.NameID.Value) == "" {
		return nil, fmt.Errorf("%w: the assertion names nobody", ErrRejected)
	}
	nameID := strings.TrimSpace(a.Subject.NameID.Value)
	format := saml.NameIDFormat(a.Subject.NameID.Format)
	if format == saml.TransientNameIDFormat {
		// It is another value at the next sign-in, so it cannot identify an account.
		return nil, fmt.Errorf("%w: transient NameID, configure a persistent one", ErrRejected)
	}
	if format == saml.EmailAddressNameIDFormat {
		nameID = domain.NormaliseEmail(nameID)
	}

	email := p.email(a)
	if email == "" && p.emailAttribute == "" && format == saml.EmailAddressNameIDFormat {
		email = nameID
	}
	sum := sha256.Sum256([]byte(p.sp.IDPMetadata.EntityID + "\x00" + nameID))
	return &Identity{Subject: hex.EncodeToString(sum[:]), Email: email, Name: displayName(a)}, nil
}

var (
	emailAttributes = []string{
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
		"urn:oid:0.9.2342.19200300.100.1.3",
		"email", "mail", "emailAddress",
	}
	nameAttributes = []string{
		"http://schemas.microsoft.com/identity/claims/displayname",
		"urn:oid:2.16.840.1.113730.3.1.241",
		"displayName", "name",
	}
)

func (p *Provider) email(a *saml.Assertion) string {
	names := emailAttributes
	if p.emailAttribute != "" {
		names = []string{p.emailAttribute}
	}
	return single(a, names)
}

func displayName(a *saml.Assertion) string { return single(a, nameAttributes) }

// single returns the value of the first of names the assertion carries. An
// attribute with several values gives none: nothing says which one is meant.
func single(a *saml.Assertion, names []string) string {
	for _, name := range names {
		var values []string
		for _, st := range a.AttributeStatements {
			for _, attr := range st.Attributes {
				if attr.Name != name {
					continue
				}
				for _, v := range attr.Values {
					if s := strings.TrimSpace(v.Value); s != "" {
						values = append(values, s)
					}
				}
			}
		}
		if len(values) == 1 {
			return values[0]
		}
		if len(values) > 1 {
			return ""
		}
	}
	return ""
}

// Metadata is the service provider metadata an identity provider imports. It
// asks for signed assertions.
func (p *Provider) Metadata() ([]byte, error) {
	md := p.sp.Metadata()
	want := true
	for i := range md.SPSSODescriptors {
		md.SPSSODescriptors[i].WantAssertionsSigned = &want
	}
	out, err := xml.MarshalIndent(md, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
