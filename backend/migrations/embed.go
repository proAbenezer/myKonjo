// Package migrations embeds the SQL migration files so the server and CI run
// exactly the same migrations.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
