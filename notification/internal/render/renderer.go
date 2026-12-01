package render

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	texttemplate "text/template"

	"github.com/farhapartex/utube/notification/internal/domain"
)

type Result struct {
	Subject  string
	HTMLBody string
	TextBody string
}

// Renderer executes stored templates. HTML uses html/template so values supplied by users are escaped.
type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(tpl domain.EmailTemplate, data any) (Result, error) {
	subject, err := executeText(tpl.Key+":subject", tpl.Subject, data)
	if err != nil {
		return Result{}, err
	}
	text, err := executeText(tpl.Key+":text", tpl.TextBody, data)
	if err != nil {
		return Result{}, err
	}
	html, err := executeHTML(tpl.Key+":html", tpl.HTMLBody, data)
	if err != nil {
		return Result{}, err
	}
	return Result{Subject: subject, HTMLBody: html, TextBody: text}, nil
}

func executeText(name, body string, data any) (string, error) {
	t, err := texttemplate.New(name).Option("missingkey=error").Parse(body)
	if err != nil {
		return "", fmt.Errorf("render: parse %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render: execute %s: %w", name, err)
	}
	return buf.String(), nil
}

func executeHTML(name, body string, data any) (string, error) {
	t, err := htmltemplate.New(name).Option("missingkey=error").Parse(body)
	if err != nil {
		return "", fmt.Errorf("render: parse %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render: execute %s: %w", name, err)
	}
	return buf.String(), nil
}
