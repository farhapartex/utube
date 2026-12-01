package seed

import (
	"slices"
	"strings"
	"testing"

	"github.com/farhapartex/utube/notification/internal/render"
)

func TestDefaultTemplatesRenderWithSampleData(t *testing.T) {
	renderer := render.NewRenderer()

	for _, d := range definitions {
		t.Run(d.key, func(t *testing.T) {
			tpl, err := load(d)
			if err != nil {
				t.Fatalf("load: %v", err)
			}

			out, err := renderer.Render(tpl, d.sample)
			if err != nil {
				t.Fatalf("render: %v", err)
			}

			for part, body := range map[string]string{"subject": out.Subject, "html": out.HTMLBody, "text": out.TextBody} {
				if strings.TrimSpace(body) == "" {
					t.Errorf("%s rendered empty", part)
				}
			}
		})
	}
}

func TestDefinitionKeysAreUnique(t *testing.T) {
	keys := make([]string, 0, len(definitions))
	for _, d := range definitions {
		if slices.Contains(keys, d.key) {
			t.Errorf("duplicate template key %q", d.key)
		}
		keys = append(keys, d.key)
	}
}
