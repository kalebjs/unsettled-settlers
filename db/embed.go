// Package db embeds the SQL migrations so the server can migrate itself on
// startup without shipping loose files.
package db

import "embed"

// Migrations contains the goose-formatted SQL migration files.
//
//go:embed migrations/*.sql
var Migrations embed.FS
