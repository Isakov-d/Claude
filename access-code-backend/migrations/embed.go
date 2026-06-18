// Package migrations embeds the SQL migration files so the binary is
// self-contained (no external migration tooling required).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
