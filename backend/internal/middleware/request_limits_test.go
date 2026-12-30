// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"

	"github.com/opendefender/openrisk/pkg/fileupload"
)

func TestRequestLimits_OnlyEvidenceTransfersGetMore(t *testing.T) {
	const form, js = "multipart/form-data; boundary=x", "application/json"
	upload := fasthttp.RequestConfig{MaxRequestBodySize: fileupload.EvidenceMaxBody, ReadTimeout: evidenceTransferTimeout}
	download := fasthttp.RequestConfig{WriteTimeout: evidenceTransferTimeout}

	for _, tc := range []struct {
		method, uri, ct string
		want            fasthttp.RequestConfig
	}{
		{"POST", "/api/v1/evidence", form, upload},
		{"POST", "/api/v1/evidence?x=1", form, upload},
		{"POST", "/api/v1/evidence/abc/versions", form, upload},
		{"POST", "/api/v1/compliance/controls/abc/evidences", form, upload},
		{"GET", "/api/v1/evidence/abc/download", "", download},
		{"GET", "/api/v1/compliance/evidences/abc/download", "", download},

		{"POST", "/api/v1/evidence", js, fasthttp.RequestConfig{}},
		{"PUT", "/api/v1/evidence", form, fasthttp.RequestConfig{}},
		{"POST", "/api/v1/auth/login", form, fasthttp.RequestConfig{}},
		{"POST", "/api/v1/auth/login?/api/v1/evidence", form, fasthttp.RequestConfig{}},
		{"POST", "/api/v1/evidence/a/b/versions", form, fasthttp.RequestConfig{}},
		{"POST", "/api/v1/evidence//versions", form, fasthttp.RequestConfig{}},
		{"POST", "/api/v1/evidence/abc/links", form, fasthttp.RequestConfig{}},
		{"GET", "/api/v1/evidence", "", fasthttp.RequestConfig{}},
	} {
		var h fasthttp.RequestHeader
		h.SetMethod(tc.method)
		h.SetRequestURI(tc.uri)
		h.SetContentType(tc.ct)
		if got := RequestLimits(&h); got != tc.want {
			t.Errorf("%s %s (%s) = %+v, want %+v", tc.method, tc.uri, tc.ct, got, tc.want)
		}
	}
}

// On a real listener: fasthttp applies these limits before any handler runs.
func TestRequestLimits_OnTheWire(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true, ReadTimeout: 300 * time.Millisecond, ErrorHandler: ErrorHandler(true)})
	app.Server().HeaderReceived = RequestLimits
	size := func(c *fiber.Ctx) error {
		fh, err := c.FormFile("file")
		if err != nil {
			return err
		}
		return c.JSON(fh.Size)
	}
	app.Post("/api/v1/evidence", size)
	app.Post("/api/v1/other", size)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	base := "http://" + ln.Addr().String()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("file", "a.pdf")
	_, _ = part.Write(make([]byte, fileupload.EvidenceMaxBytes))
	_ = w.Close()

	// A file at the limit passes, and slower than the server's own read timeout.
	slow := &pausingReader{r: bytes.NewReader(body.Bytes()), pause: 600 * time.Millisecond}
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/evidence", slow)
	req.ContentLength = int64(body.Len())
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("evidence upload: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(b) != "15728640" {
		t.Fatalf("evidence upload = %d %s", resp.StatusCode, b)
	}

	// The same body anywhere else is still over the 4 MB ceiling, and so is one
	// over the evidence ceiling. Only headers are sent, see postBig.
	for path, n := range map[string]int{"/api/v1/other": body.Len(), "/api/v1/evidence": fileupload.EvidenceMaxBody + 1} {
		if code := declareBody(t, ln.Addr().String(), path, w.FormDataContentType(), n); code != http.StatusRequestEntityTooLarge {
			t.Errorf("%s with %d bytes = %d, want 413", path, n, code)
		}
	}
}

// pausingReader waits once, after the first read.
type pausingReader struct {
	r     io.Reader
	pause time.Duration
	reads int
}

func (p *pausingReader) Read(b []byte) (int, error) {
	if p.reads++; p.reads == 2 {
		time.Sleep(p.pause)
	}
	return p.r.Read(b)
}

func declareBody(t *testing.T, addr, path, contentType string, size int) int {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: x\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", path, contentType, size)
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
