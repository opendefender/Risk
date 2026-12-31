// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package authmail

import (
	"context"
	"fmt"
	"time"
)

// SendEmailVerification welcomes a new account and asks it to confirm its
// address (#1869). The same mail answers a request for a new link.
func (m *Mailer) SendEmailVerification(ctx context.Context, to, fullName, link, locale string) error {
	if m == nil || m.sender == nil {
		return nil
	}
	c := emailVerificationCopy(locale, displayName(fullName, locale), link)
	return m.sender.SendEmail(ctx, to, c.subject, m.render(c))
}

// SendWelcome greets an account that has nothing to confirm, on an install where
// the confirmation step is off (#1869).
func (m *Mailer) SendWelcome(ctx context.Context, to, fullName, locale string) error {
	if m == nil || m.sender == nil {
		return nil
	}
	c := welcomeCopy(locale, displayName(fullName, locale))
	return m.sender.SendEmail(ctx, to, c.subject, m.render(c))
}

// SendUnconfirmedAccountNotice warns that an account whose address was never
// confirmed, and that nobody uses, is about to be deleted (#1869).
func (m *Mailer) SendUnconfirmedAccountNotice(ctx context.Context, to, fullName, signInURL string, deletionDate time.Time, locale string) error {
	if m == nil || m.sender == nil {
		return nil
	}
	c := unconfirmedAccountCopy(locale, displayName(fullName, locale), signInURL, deletionDate)
	return m.sender.SendEmail(ctx, to, c.subject, m.render(c))
}

func emailVerificationCopy(locale, name, link string) copyBlock {
	hours := 24 // mirrors domain.EmailVerificationTTL
	if locale == "en" {
		return copyBlock{
			subject: "Confirm your email address for OpenDefender Risk",
			heading: "Welcome. Confirm your email address",
			paragraphs: []string{
				fmt.Sprintf("Hello %s,", name),
				"Your OpenDefender Risk account is ready and you can already explore it. Confirm this address to invite colleagues, export your data and create API tokens.",
				fmt.Sprintf("The link works once and expires in %d hours.", hours),
			},
			ctaLabel: "Confirm my address",
			ctaURL:   link,
			footnote: "If you didn't create this account, ignore this email: someone probably mistyped their own address.",
		}
	}
	return copyBlock{
		subject: "Confirmez votre adresse e-mail pour OpenDefender Risk",
		heading: "Bienvenue. Confirmez votre adresse e-mail",
		paragraphs: []string{
			fmt.Sprintf("Bonjour %s,", name),
			"Votre compte OpenDefender Risk est prêt et vous pouvez déjà l'explorer. Confirmez cette adresse pour inviter des collègues, exporter vos données et créer des jetons d'API.",
			fmt.Sprintf("Le lien est à usage unique et expire dans %d heures.", hours),
		},
		ctaLabel: "Confirmer mon adresse",
		ctaURL:   link,
		footnote: "Si vous n'avez pas créé ce compte, ignorez cet e-mail : quelqu'un s'est sans doute trompé en saisissant sa propre adresse.",
	}
}

func welcomeCopy(locale, name string) copyBlock {
	if locale == "en" {
		return copyBlock{
			subject: "Welcome to OpenDefender Risk",
			heading: "Your account is ready",
			paragraphs: []string{
				fmt.Sprintf("Hello %s,", name),
				"Your OpenDefender Risk account has been created. Sign in with this address to start your risk register.",
			},
			footnote: "If you didn't create this account, contact the administrator of this OpenDefender Risk install.",
		}
	}
	return copyBlock{
		subject: "Bienvenue sur OpenDefender Risk",
		heading: "Votre compte est prêt",
		paragraphs: []string{
			fmt.Sprintf("Bonjour %s,", name),
			"Votre compte OpenDefender Risk a été créé. Connectez-vous avec cette adresse pour commencer votre registre des risques.",
		},
		footnote: "Si vous n'avez pas créé ce compte, contactez l'administrateur de cette installation OpenDefender Risk.",
	}
}

func unconfirmedAccountCopy(locale, name, signInURL string, deletionDate time.Time) copyBlock {
	if locale == "en" {
		return copyBlock{
			subject: "Your OpenDefender Risk account will be deleted",
			heading: "This account was never confirmed",
			paragraphs: []string{
				fmt.Sprintf("Hello %s,", name),
				fmt.Sprintf("Nobody has confirmed the address of this OpenDefender Risk account or signed in to it recently. It will be deleted, with its organisation and data, after %s.", englishDate(deletionDate)),
				"To keep it, sign in before that date and confirm your address from the banner at the top of the page.",
			},
			ctaLabel: "Sign in",
			ctaURL:   signInURL,
			footnote: "If you didn't create this account, you have nothing to do.",
		}
	}
	return copyBlock{
		subject: "Votre compte OpenDefender Risk va être supprimé",
		heading: "Ce compte n'a jamais été confirmé",
		paragraphs: []string{
			fmt.Sprintf("Bonjour %s,", name),
			fmt.Sprintf("Personne n'a confirmé l'adresse de ce compte OpenDefender Risk ni ne s'y est connecté récemment. Il sera supprimé, avec son organisation et ses données, après le %s.", frenchDay(deletionDate)),
			"Pour le conserver, connectez-vous avant cette date et confirmez votre adresse depuis le bandeau en haut de la page.",
		},
		ctaLabel: "Se connecter",
		ctaURL:   signInURL,
		footnote: "Si vous n'avez pas créé ce compte, vous n'avez rien à faire.",
	}
}
