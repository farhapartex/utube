// Package migrations embeds the versioned SQL files so the binary carries its own schema history.
package migrations

import "embed"

//go:embed *
var FS embed.FS
