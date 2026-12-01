// Package links builds URLs into the web UI for use in notifications.
package links

import (
	"fmt"
	"net/url"
)

const (
	activationPath = "/activate"
	loginPath      = "/login"
)

type Builder struct {
	base *url.URL
}

func NewBuilder(uiBaseURL string) (*Builder, error) {
	base, err := url.Parse(uiBaseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("links: UI_BASE_URL must be an absolute URL such as http://localhost:3000, got %q", uiBaseURL)
	}
	return &Builder{base: base}, nil
}

// ActivationURL returns the UI page that lets the user confirm activation with the given token.
func (b *Builder) ActivationURL(token string) string {
	return b.build(activationPath, url.Values{"token": {token}})
}

func (b *Builder) LoginURL() string {
	return b.build(loginPath, nil)
}

func (b *Builder) build(path string, query url.Values) string {
	u := *b.base
	u.Path = u.Path + path
	u.RawQuery = query.Encode()
	return u.String()
}
