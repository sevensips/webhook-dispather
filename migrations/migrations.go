// Package migrations embeds the raw SQL migration files into the compiled
// binary so the app can apply its own schema on startup without needing a
// separate migration tool baked into the Docker image.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
