// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package scanner

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/opendefender/openrisk/internal/domain"
)

// MinAllowedPrefixIPv4 is the smallest CIDR block (largest network) an
// agent-based scan may target: /24. Anything wider is rejected both here
// (config-time) and on the Agent (scan-time). Master Prompt V5.
const MinAllowedPrefixIPv4 = 24

// agentScanner represents the on-prem providers ("nmap", "agent"). Their Scan is
// executed by the Agent, never in this backend — so Scan here is a guard that
// returns an error. What this type actually contributes is Validate: the
// server-side target-scope check performed when a ScanConfig is created.
type agentScanner struct {
	name     string
	provider domain.ScannerProvider
}

func newAgentScanner(name string, provider domain.ScannerProvider) *agentScanner {
	return &agentScanner{name: name, provider: provider}
}

// NewNmapScanner / NewAgentScanner register the two agent-based providers.
func NewNmapScanner() Scanner { return newAgentScanner("Nmap On-Prem Scanner", domain.ProviderNmap) }
func NewAgentScanner() Scanner {
	return newAgentScanner("OpenDefender Risk Agent Scanner", domain.ProviderAgent)
}

func (s *agentScanner) Name() string       { return s.name }
func (s *agentScanner) Provider() string   { return string(s.provider) }
func (s *agentScanner) IsAgentBased() bool { return true }

// Validate enforces the target-scope rule: every target must be a single host or
// a CIDR no wider than /24. Empty target lists are rejected — an agent scan with
// no scope is a mistake, not a "scan everything".
func (s *agentScanner) Validate(_ context.Context, cfg ScanConfig) error {
	if len(cfg.Targets) == 0 {
		return domain.NewValidationError("agent scan requires at least one target (CIDR ≤ /24 or host)")
	}
	for _, t := range cfg.Targets {
		if err := ValidateTarget(t); err != nil {
			return err
		}
	}
	return nil
}

// Scan is never executed for agent-based providers — the Agent runs nmap/osquery
// on-prem and pushes results. Returning an error keeps the invariant explicit if
// anything ever tries to run it in-process.
func (s *agentScanner) Scan(_ context.Context, _ ScanConfig) (<-chan AssetDiscovery, <-chan FindingDiscovery, <-chan error) {
	assets := make(chan AssetDiscovery)
	findings := make(chan FindingDiscovery)
	errs := make(chan error, 1)
	errs <- fmt.Errorf("%s is agent-based: nmap/osquery run on the on-prem Agent, never in the SaaS backend", s.provider)
	close(assets)
	close(findings)
	close(errs)
	return assets, findings, errs
}

// ValidateTarget checks a single agent target: either a bare IP/hostname or a
// CIDR of prefix ≥ /24 (IPv4) / ≥ /120 (IPv6, the equivalent 256-address block).
func ValidateTarget(t string) error {
	t = strings.TrimSpace(t)
	if t == "" {
		return domain.NewValidationError("empty target")
	}
	if strings.Contains(t, "/") {
		ip, ipnet, err := net.ParseCIDR(t)
		if err != nil {
			return domain.NewValidationError(fmt.Sprintf("invalid CIDR %q: %v", t, err))
		}
		ones, _ := ipnet.Mask.Size()
		if ip.To4() != nil {
			if ones < MinAllowedPrefixIPv4 {
				return domain.NewValidationError(fmt.Sprintf("target %q is wider than /24 and was refused (scope limit)", t))
			}
		} else if ones < 120 {
			return domain.NewValidationError(fmt.Sprintf("IPv6 target %q is wider than /120 and was refused (scope limit)", t))
		}
		return nil
	}
	// Bare host: accept an IP or a plausible hostname.
	if net.ParseIP(t) != nil {
		return nil
	}
	if !numericOnly(t) && isHostname(t) {
		return nil
	}
	return domain.NewValidationError(fmt.Sprintf("invalid target %q: not an IP, hostname or CIDR", t))
}

// numericOnly reports whether s is made only of digits, dots and hyphens. nmap
// reads such a string as an IPv4 octet range ("10.0.0.1-254",
// "1-223.0-255.0-255.0-255"), which would escape the /24 scope while passing
// the hostname grammar. A real IP was accepted before this check runs, and a
// DNS name never has an all-numeric top label (RFC 3696 §2), so nothing valid
// is lost (GHSA-7qhf-897r-4rhq).
func numericOnly(s string) bool {
	for _, r := range s {
		if !(r == '.' || r == '-' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// isHostname accepts an RFC 1123 hostname: dot-separated labels of 1–63
// letters, digits or hyphens, where a label never starts or ends with a hyphen.
// The leading-hyphen rule is a security boundary, not pedantry: the Agent hands
// targets to nmap, and a target such as "-iR1000" would be read as an option
// (random internet hosts, outside the /24 scope). GHSA-7qhf-897r-4rhq.
func isHostname(h string) bool {
	if len(h) == 0 || len(h) > 253 {
		return false
	}
	for _, label := range strings.Split(h, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
				return false
			}
		}
	}
	return true
}
