package migrations

import "embed"

// FS embeds SQL migration files.
//
//go:embed *.sql *.up.sql *.down.sql
var FS embed.FS
