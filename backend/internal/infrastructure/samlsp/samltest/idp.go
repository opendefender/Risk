// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

// Package samltest is a small SAML identity provider for tests. It signs what it
// issues with a key made for the test.
package samltest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/xml"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml"
	dsig "github.com/russellhaering/goxmldsig"
	"github.com/stretchr/testify/require"
)

// Names every test uses.
const (
	EntityID = "https://risk.example.com/saml"
	ACSURL   = "https://risk.example.com/api/v1/auth/saml2/acs"
	idpURL   = "https://idp.example.com"
)

// IDP is the identity provider.
type IDP struct {
	t   *testing.T
	idp *saml.IdentityProvider
}

// New makes an identity provider with its own key.
func New(t *testing.T) *IDP {
	t.Helper()
	return newIDP(t, time.Now().Add(time.Hour))
}

// NewExpired makes one whose signing certificate has expired.
func NewExpired(t *testing.T) *IDP {
	t.Helper()
	return newIDP(t, time.Now().Add(-time.Minute))
}

func newIDP(t *testing.T, notAfter time.Time) *IDP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "idp"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	base, err := url.Parse(idpURL)
	require.NoError(t, err)
	return &IDP{t: t, idp: &saml.IdentityProvider{
		Key: key, Certificate: cert,
		MetadataURL: *base.JoinPath("metadata"), SSOURL: *base.JoinPath("sso"),
		SignatureMethod: dsig.RSASHA256SignatureMethod,
	}}
}

// MetadataFile writes the provider's metadata and returns the path.
func (i *IDP) MetadataFile() string {
	i.t.Helper()
	raw, err := xml.Marshal(i.idp.Metadata())
	require.NoError(i.t, err)
	path := filepath.Join(i.t.TempDir(), "idp.xml")
	require.NoError(i.t, os.WriteFile(path, raw, 0o600))
	return path
}

// Reply describes the response to issue. The zero value of every field but
// Metadata, Redirect and NameID is a correct sign-in.
type Reply struct {
	Metadata     []byte // the service provider's, as it publishes it
	Redirect     string // where the service provider sent the browser
	NameID       string
	NameIDFormat string
	Attributes   map[string][]string

	Edit       func(*saml.Assertion) // before signing
	Unsigned   bool                  // drop every signature
	SignOnly   string                // keep one signature only: "Response" or "Assertion"
	SHA1       bool                  // sign with SHA-1
	Tamper     func([]byte) []byte   // after signing
	StatusCode string                // answer with an error instead
}

// Respond issues the SAMLResponse form value.
func (i *IDP) Respond(r Reply) string {
	i.t.Helper()
	var sp saml.EntityDescriptor
	require.NoError(i.t, xml.Unmarshal(r.Metadata, &sp))
	idp := *i.idp
	idp.ServiceProviderProvider = spProvider{&sp}
	if r.SHA1 {
		idp.SignatureMethod = dsig.RSASHA1SignatureMethod
	}

	req, err := saml.NewIdpAuthnRequest(&idp, httptest.NewRequest(http.MethodGet, r.Redirect, nil))
	require.NoError(i.t, err)
	require.NoError(i.t, req.Validate())

	if r.StatusCode != "" {
		require.NoError(i.t, req.MakeErrorResponse(r.StatusCode, "", "refused"))
	} else {
		format := r.NameIDFormat
		if format == "" {
			format = string(saml.PersistentNameIDFormat)
		}
		session := &saml.Session{
			ID: "s1", Index: "s1", CreateTime: time.Now(), ExpireTime: time.Now().Add(time.Hour),
			NameID: r.NameID, NameIDFormat: format,
		}
		for name, values := range r.Attributes {
			attr := saml.Attribute{Name: name}
			for _, v := range values {
				attr.Values = append(attr.Values, saml.AttributeValue{Type: "xs:string", Value: v})
			}
			session.CustomAttributes = append(session.CustomAttributes, attr)
		}
		require.NoError(i.t, saml.DefaultAssertionMaker{}.MakeAssertion(req, session))
		if r.Edit != nil {
			r.Edit(req.Assertion)
		}
		require.NoError(i.t, req.MakeResponse())
	}

	doc := etree.NewDocument()
	doc.SetRoot(req.ResponseEl)
	if r.SignOnly != "" {
		i.keepOneSignature(req, doc, r.SignOnly)
	}
	if r.Unsigned {
		dropSignatures(doc.Root(), "//Signature")
	}
	raw, err := doc.WriteToBytes()
	require.NoError(i.t, err)
	if r.Tamper != nil {
		raw = r.Tamper(raw)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

// keepOneSignature leaves the response, or the assertion, as the only signed
// element. A response signature covers the assertion as it is, so it is made
// again once the assertion's own is gone.
func (i *IDP) keepOneSignature(req *saml.IdpAuthnRequest, doc *etree.Document, element string) {
	i.t.Helper()
	root := doc.Root()
	dropSignatures(root, "./Signature")
	if element == "Assertion" {
		return
	}
	dropSignatures(root, "./Assertion/Signature")
	cert := tls.Certificate{Certificate: [][]byte{req.IDP.Certificate.Raw}, PrivateKey: req.IDP.Key, Leaf: req.IDP.Certificate}
	ctx := dsig.NewDefaultSigningContext(dsig.TLSCertKeyStore(cert))
	ctx.Canonicalizer = dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("")
	require.NoError(i.t, ctx.SetSignatureMethod(dsig.RSASHA256SignatureMethod))
	sig, err := ctx.ConstructSignature(root, true)
	require.NoError(i.t, err)
	root.InsertChildAt(1, sig) // after Issuer, where the schema puts it
}

func dropSignatures(root *etree.Element, path string) {
	for _, sig := range root.FindElements(path) {
		sig.Parent().RemoveChild(sig)
	}
}

type spProvider struct{ md *saml.EntityDescriptor }

func (p spProvider) GetServiceProvider(_ *http.Request, id string) (*saml.EntityDescriptor, error) {
	if id != p.md.EntityID {
		return nil, os.ErrNotExist
	}
	return p.md, nil
}
