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

type templateMeta struct {
	key         string
	dir         string
	name        string
	description string
	variables   []string
}

var defaults = []templateMeta{
	{
		key:         domain.TemplateAccountRegistered,
		dir:         "account_registered",
		name:        "Account registered",
		description: "Sent to a user right after signup.",
		variables:   []string{"Name", "Email", "AppName", "JoinedAt"},
	},
}

func EmailTemplates() ([]domain.EmailTemplate, error) {
	now := time.Now().UTC()
	out := make([]domain.EmailTemplate, 0, len(defaults))

	for _, m := range defaults {
		subject, err := read(m.dir, "subject.txt")
		if err != nil {
			return nil, err
		}
		html, err := read(m.dir, "body.html")
		if err != nil {
			return nil, err
		}
		text, err := read(m.dir, "body.txt")
		if err != nil {
			return nil, err
		}

		out = append(out, domain.EmailTemplate{
			Key:         m.key,
			Name:        m.name,
			Description: m.description,
			Subject:     strings.TrimSpace(subject),
			HTMLBody:    html,
			TextBody:    text,
			Variables:   m.variables,
			Version:     1,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}
	return out, nil
}

func read(dir, file string) (string, error) {
	b, err := templateFS.ReadFile(path.Join("templates", dir, file))
	if err != nil {
		return "", fmt.Errorf("seed: read %s/%s: %w", dir, file, err)
	}
	return string(b), nil
}
