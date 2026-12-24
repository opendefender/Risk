// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package otp

import (
	"testing"

	"github.com/pquerna/otp"
)

// The authenticator app shows the issuer next to the code. The product name has a
// space, so a badly encoded URI would show "OpenDefender%20Risk" or be refused.
func TestProvisioningURL_NamesTheProduct(t *testing.T) {
	key, err := otp.NewKeyFromURL(provisioningURL("JBSWY3DPEHPK3PXP", "ada@example.com"))
	if err != nil {
		t.Fatalf("provisioning URL does not parse: %v", err)
	}
	if got := key.Issuer(); got != "OpenDefender Risk" {
		t.Errorf("issuer = %q, want %q", got, "OpenDefender Risk")
	}
	if got := key.AccountName(); got != "ada@example.com" {
		t.Errorf("account = %q", got)
	}
	if got := key.Secret(); got != "JBSWY3DPEHPK3PXP" {
		t.Errorf("secret = %q", got)
	}
}

// These characters are legal in the local part of an address and are syntax in a
// URI: unescaped, "?" and "#" cut the secret off and "%" makes the URI invalid.
func TestProvisioningURL_EscapesTheAddress(t *testing.T) {
	for _, email := range []string{"a%b@example.com", "a?b@example.com", "a#b@example.com", "a/b@example.com", "a+b@example.com"} {
		t.Run(email, func(t *testing.T) {
			key, err := otp.NewKeyFromURL(provisioningURL("JBSWY3DPEHPK3PXP", email))
			if err != nil {
				t.Fatalf("provisioning URL does not parse: %v", err)
			}
			if got := key.AccountName(); got != email {
				t.Errorf("account = %q, want %q", got, email)
			}
			if got := key.Secret(); got != "JBSWY3DPEHPK3PXP" {
				t.Errorf("secret = %q", got)
			}
			if got := key.Issuer(); got != "OpenDefender Risk" {
				t.Errorf("issuer = %q", got)
			}
		})
	}
}
