// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/opendefender/openrisk/pkg/i18n"
)

// maxLocalizedBody bounds the responses that are parsed again to be worded.
const maxLocalizedBody = 1 << 20

// localizeKey marks a request Localize is mounted on, so ErrorHandler words its
// own output for the same requests and no other.
const localizeKey = "localize"

// Localize words the human text of JSON responses in the caller's interface
// language, which the web client sends as Accept-Language (#1980).
//
// Handlers keep writing their message once; only values the pkg/i18n catalogue
// knows are replaced. Status codes, keys and machine codes are never changed.
func Localize() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals(localizeKey, true)
		if err := c.Next(); err != nil {
			// ErrorHandler writes and words this one.
			return err
		}
		localizeResponse(c)
		return nil
	}
}

// Language is the interface language of the request, French when it names none.
func Language(c *fiber.Ctx) i18n.Lang {
	return i18n.Parse(c.Get(fiber.HeaderAcceptLanguage))
}

// codeMessages adds a sentence to the responses whose "error" is a machine code
// the client compares: the code stays, the person reads the message.
var codeMessages = map[string]bool{"validation_failed": true, "evidence_required": true, "invalid_period": true}

// keys says which string values of a response are prose for a person.
type keys struct {
	everywhere map[string]bool // at any depth
	top        map[string]bool // on the root object only
}

func keysFor(status int, path string) keys {
	k := keys{top: map[string]bool{"message": true, "delivery_detail": true}}
	switch {
	case status >= http.StatusBadRequest:
		k.top = map[string]bool{"message": true, "error": true, "msg": true, "details": true}
	case strings.Contains(path, "/automation"):
		// Rule health, dry runs and channel tests explain themselves in a 200.
		k.everywhere = map[string]bool{"health_detail": true, "subject_source": true, "conditions_detail": true, "detail": true}
	}
	return k
}

func localizeResponse(c *fiber.Ctx) {
	res := c.Response()
	if res.IsBodyStream() || !bytes.HasPrefix(res.Header.ContentType(), []byte(fiber.MIMEApplicationJSON)) {
		return
	}
	// A download is the tenant's file, byte for byte.
	if disposition := res.Header.Peek(fiber.HeaderContentDisposition); bytes.HasPrefix(bytes.ToLower(disposition), []byte("attachment")) {
		return
	}
	// The same URL reads differently per language, translated this time or not.
	c.Vary(fiber.HeaderAcceptLanguage)
	body := res.Body()
	if len(body) == 0 || len(body) > maxLocalizedBody || body[0] != '{' {
		return
	}
	k := keysFor(res.StatusCode(), c.Path())

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber() // figures go back out exactly as they came
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return
	}

	lang := Language(c)
	changed := false
	word := func(m map[string]any, key string) {
		if s, ok := m[key].(string); ok {
			if out := i18n.Translate(lang, s); out != s {
				m[key] = out
				changed = true
			}
		}
	}

	if res.StatusCode() >= http.StatusBadRequest {
		if code, ok := root["error"].(string); ok && codeMessages[code] {
			if _, has := root["message"]; !has {
				root["message"] = i18n.Translate(lang, code+"_message")
				changed = true
			}
		}
	}
	for key := range k.top {
		word(root, key)
	}
	// Per-row problems of a refused document or an import preview.
	switch errs := root["errors"].(type) {
	case []any:
		for _, row := range errs {
			if m, ok := row.(map[string]any); ok {
				word(m, "message")
			}
		}
	case map[string]any: // one sentence per refused field
		if res.StatusCode() >= http.StatusBadRequest {
			for field := range errs {
				word(errs, field)
			}
		}
	}
	if len(k.everywhere) > 0 {
		var walk func(any)
		walk = func(v any) {
			switch t := v.(type) {
			case map[string]any:
				for key, child := range t {
					if k.everywhere[key] {
						word(t, key)
					}
					walk(child)
				}
			case []any:
				for _, child := range t {
					walk(child)
				}
			}
		}
		walk(root)
	}

	if !changed {
		return
	}
	out, err := json.Marshal(root)
	if err != nil {
		return
	}
	res.SetBodyRaw(out)
}
