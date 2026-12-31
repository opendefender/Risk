-- #1916 — reverts 0096. Pending email-change links stop working; no account's
-- email is touched, since confirmed changes live in users.email.

DROP TABLE IF EXISTS email_change_tokens;
