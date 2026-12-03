// Package read embeds the versioned SQL files of the read database.
package read

import "embed"

//go:embed *
var FS embed.FS
