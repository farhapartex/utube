// Package seed provides the default email templates inserted on startup when they are missing.
package seed

import (
	"embed"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/farhapartex/utube/notification/internal/domain"
)

//go:embed templates
var templateFS embed.FS

type definition struct {
	key         string
	dir         string
	name        string
	description string
	variables   []string
	// sample is rendered by tests so a broken template fails the build, not a real email
	sample any
}

// define builds a definition from a spec; the sample must match the spec's data type.
func define[T any](spec domain.TemplateSpec[T], dir, name, description string, sample T) definition {
	return definition{
		key:         spec.Key,
		dir:         dir,
		name:        name,
		description: description,
		variables:   spec.Variables(),
		sample:      sample,
	}
}

var sampleTime = time.Date(2026, time.January, 15, 10, 0, 0, 0, time.UTC)

var definitions = []definition{
	define(domain.VerifyEmail, "verify_email",
		"Verify email", "Sent right after signup with the single-use activation link.",
		domain.VerifyEmailData{
			Name:          "Jane Doe",
			AppName:       "U-tube",
			ActivationURL: "http://localhost:3000/activate?token=sample",
			ExpiresAt:     sampleTime.Add(24 * time.Hour),
		}),
	define(domain.AccountActivated, "account_activated",
		"Account activated", "Onboarding email sent once the account is activated.",
		domain.AccountActivatedData{
			Name:        "Jane Doe",
			AppName:     "U-tube",
			LoginURL:    "http://localhost:3000/login",
			ActivatedAt: sampleTime,
		}),
}

func EmailTemplates() ([]domain.EmailTemplate, error) {
	now := time.Now().UTC()
	out := make([]domain.EmailTemplate, 0, len(definitions))

	for _, d := range definitions {
		tpl, err := load(d)
		if err != nil {
			return nil, err
		}
		tpl.CreatedAt = now
		tpl.UpdatedAt = now
		out = append(out, tpl)
	}
	return out, nil
}

func load(d definition) (domain.EmailTemplate, error) {
	subject, err := read(d.dir, "subject.txt")
	if err != nil {
		return domain.EmailTemplate{}, err
	}
	html, err := read(d.dir, "body.html")
	if err != nil {
		return domain.EmailTemplate{}, err
	}
	text, err := read(d.dir, "body.txt")
	if err != nil {
		return domain.EmailTemplate{}, err
	}

	return domain.EmailTemplate{
		Key:         d.key,
		Name:        d.name,
		Description: d.description,
		Subject:     strings.TrimSpace(subject),
		HTMLBody:    html,
		TextBody:    text,
		Variables:   d.variables,
		Version:     1,
	}, nil
}

func read(dir, file string) (string, error) {
	b, err := templateFS.ReadFile(path.Join("templates", dir, file))
	if err != nil {
		return "", fmt.Errorf("seed: read %s/%s: %w", dir, file, err)
	}
	return string(b), nil
}
