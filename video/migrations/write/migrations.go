// Package write embeds the versioned SQL files of the write database.
package write

import "embed"

//go:embed *
var FS embed.FS
