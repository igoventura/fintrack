// Package migrations embeds the goose SQL migrations into the binary so a
// container can migrate on startup without extra files.
package migrations

import "embed"

// FS holds the goose SQL files at its root.
//
//go:embed *.sql
var FS embed.FS
