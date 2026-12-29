// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

// AuditOrigin is where a request came from, as the audit trail records it. It is
// built by the HTTP layer and handed to a use case that writes its own entry.
type AuditOrigin struct {
	ActorType  string
	ActorLabel string
	IPAddress  string
	UserAgent  string
	RequestID  string
	Method     string
	Path       string
}

// Stamp writes the origin on an entry. An origin that names no actor type leaves
// the entry's own.
func (o AuditOrigin) Stamp(e *AuditEvent) {
	if e == nil {
		return
	}
	if o.ActorType != "" {
		e.ActorType = o.ActorType
		e.ActorLabel = o.ActorLabel
	}
	e.IPAddress = o.IPAddress
	e.UserAgent = o.UserAgent
	e.RequestID = o.RequestID
	e.Method = o.Method
	e.Path = o.Path
}
