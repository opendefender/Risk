// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"bytes"
	"strings"
	"time"

	"github.com/valyala/fasthttp"

	"github.com/opendefender/openrisk/pkg/fileupload"
)

// evidenceTransferTimeout bounds the transfer of one evidence file. The server's
// 10 s covers a whole request read, so 15 MB would need 12 Mbit/s of upload; two
// minutes need 1 Mbit/s.
const evidenceTransferTimeout = 2 * time.Minute

// RequestLimits is the fasthttp HeaderReceived hook: it runs once the headers
// are read and before the body is, and returns the limits of this one request.
// A zero field keeps the server's own (#1925).
//
// Raising the server's limits instead would let every route, the
// unauthenticated ones included, take 16 MB bodies and hold a connection for
// minutes. Only the routes that move an evidence file get more. Authentication
// has not run yet at this point, so the paths are matched exactly and an upload
// must be multipart.
func RequestLimits(h *fasthttp.RequestHeader) fasthttp.RequestConfig {
	path, _, _ := strings.Cut(string(h.RequestURI()), "?")
	switch {
	case h.IsPost() && isEvidenceUpload(path) && bytes.HasPrefix(h.ContentType(), []byte("multipart/form-data")):
		return fasthttp.RequestConfig{
			MaxRequestBodySize: fileupload.EvidenceMaxBody,
			ReadTimeout:        evidenceTransferTimeout,
		}
	case h.IsGet() && isEvidenceDownload(path):
		return fasthttp.RequestConfig{WriteTimeout: evidenceTransferTimeout}
	default:
		return fasthttp.RequestConfig{}
	}
}

func isEvidenceUpload(path string) bool {
	return path == "/api/v1/evidence" ||
		oneSegmentBetween(path, "/api/v1/evidence/", "/versions") ||
		oneSegmentBetween(path, "/api/v1/compliance/controls/", "/evidences")
}

func isEvidenceDownload(path string) bool {
	return oneSegmentBetween(path, "/api/v1/evidence/", "/download") ||
		oneSegmentBetween(path, "/api/v1/compliance/evidences/", "/download")
}

// oneSegmentBetween reports whether path is prefix, one path segment, suffix.
func oneSegmentBetween(path, prefix, suffix string) bool {
	rest, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return false
	}
	id, ok := strings.CutSuffix(rest, suffix)
	return ok && id != "" && !strings.Contains(id, "/")
}
