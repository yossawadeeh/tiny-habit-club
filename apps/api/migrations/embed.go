// Package migrations embeds the golang-migrate SQL files so the binary can
// migrate without the source tree. Files: {YYYYMMDDHHMMSS}_{name}.{up|down}.sql
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
