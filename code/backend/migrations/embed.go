// Package migrations carries the schema's SQL inside the binary, so the server
// can apply it on boot against the empty database the runtime creates.
package migrations

import "embed"

// FS holds every <timestamp>_<name>.up.sql and .down.sql file in this directory.
//
//go:embed *.sql
var FS embed.FS
