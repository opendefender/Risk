// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/middleware"
	authpkg "github.com/opendefender/openrisk/pkg/auth"
)

// Revocation enforcement for LIVE server-sent-event streams (#345).
//
// Every SSE endpoint here authorizes once, in the middleware, and then holds the
// connection open — realtime for up to two hours. Authorization at connect time
// is a statement about the past: a session revoked a second later kept receiving
// tenant-scoped events until the stream ended on its own.
//
// The fix is deliberately small. Each stream already ticks a keepalive every 20
// seconds, because that write is also how the server learns the client has gone.
// That tick is where the session is now re-checked, which makes the worst-case
// exposure one keepalive interval — a bound the client is told about in the
// stream's hello payload rather than one it has to infer.
//
// Only the blacklist is consulted, one Redis EXISTS for the token and one for its
// session: that is the signal that means "this session was revoked", it costs nothing per tick,
// and it is the same check the request middleware already runs on every ordinary
// call. Account deactivation and membership removal are a different signal on a
// different clock; see the issue's remainders.

// SSERevocationChecker reports whether the session identified by jti has been
// revoked. It returns the blacklist's own answer and error, unchanged.
//
// Shape matches pkg/auth.TokenBlacklistManager.CheckJTIBlacklist so main.go can
// hand over the very closure the auth middleware uses; two different revocation
// predicates would be a bug waiting to happen.
type SSERevocationChecker func(jti string) (bool, error)

// sseRevocationChecker is empty until main.go wires it. Empty is valid and means
// the streams behave exactly as before — an un-wired deployment must not panic.
//
// Atomic because stream goroutines read it while a test may be swapping it
// back in t.Cleanup; the plain variable raced there under -race (#957).
var sseRevocationChecker atomic.Pointer[SSERevocationChecker]

// SetSSERevocationChecker injects the blacklist predicate from main.go. Call
// once at boot, before the server starts serving.
func SetSSERevocationChecker(f SSERevocationChecker) {
	if f == nil {
		sseRevocationChecker.Store(nil)
		return
	}
	sseRevocationChecker.Store(&f)
}

// currentSSERevocationChecker returns the wired predicate, or nil.
func currentSSERevocationChecker() SSERevocationChecker {
	if p := sseRevocationChecker.Load(); p != nil {
		return *p
	}
	return nil
}

// sseSession identifies what a live stream was opened with: the access token and
// the session it belongs to. Either may be empty.
type sseSession struct{ jti, sid string }

// streamSession reads the token and session ids the auth middleware stored for
// this request.
//
// It must be read BEFORE the body-stream writer starts: the writer runs after
// the handler returns, and the Fiber context is recycled by then.
func streamSession(c *fiber.Ctx) sseSession {
	var s sseSession
	s.jti, _ = c.Locals("jti").(string)
	if ctx := middleware.GetContext(c); ctx != nil && ctx.SessionID != uuid.Nil {
		s.sid = ctx.SessionID.String()
	}
	return s
}

// sseSessionRevoked reports whether a live stream must be torn down now.
//
// It asks for the token and for its session: a password reset knows the session
// of another device, never that device's token id (#2025).
//
// False when no checker is wired or the stream carries neither id — a cookie session
// or a PAT reaches some of these endpoints without one, and refusing to serve
// those would be a regression, not a fix.
//
// It follows the blacklist's own fail-open posture: a Redis error answers "not
// revoked", exactly as pkg/auth.IsJTIBlacklisted does for every ordinary
// request. Diverging here would mean an outage silently closed every live stream
// while leaving every REST call authorized, which trades a availability
// incident for a security one. The consequence — an outage suspends revocation
// for the duration — is real and recorded on the issue rather than hidden here.
func sseSessionRevoked(s sseSession) bool {
	return authpkg.TokenRevoked(currentSSERevocationChecker(), s.jti, s.sid)
}

// sseRevocationInterval is the documented upper bound on how long a revoked
// session can keep receiving events. It is the keepalive period because that is
// the tick the check rides on; naming it separately is what lets the value be
// stated in the stream contract instead of inferred from an implementation.
const sseRevocationInterval = 20 * time.Second
