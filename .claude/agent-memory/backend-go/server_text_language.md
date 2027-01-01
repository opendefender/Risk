---
name: server-text-language
description: Writing any server text a person reads (API message, notice, e-mail) needs pkg/i18n entries; typed values in notices need i18n.Verbatim
metadata:
  type: project
---

Server text is written once in code and worded per reader by `backend/pkg/i18n` (#1980).

**Why:** a code review blocked the first version because notice translation rewrote text people had typed.

**How to apply:**
- A new API message needs a catalogue entry; `coverage_test.go` catches most forms. A new file whose `errors.New` reaches a person through `err.Error()` must be added to `shownAsIs`.
- A new notice sentence goes in `noticeEntries` (TranslateText matches nothing else). Wrap typed multi-line values in `i18n.Verbatim`, and `i18n.Plain` anything sent without translation (chat, ticket).
- A recipient's language is their locale, else the organisation's `default_locale`: `GormUserRepository.ContactsByIDs` / `EffectiveLocale`.
