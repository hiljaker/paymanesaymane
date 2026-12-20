package migrations

import "embed"

// FS menyimpan seluruh file migrasi SQL untuk ditanam ke binary.
//
//go:embed *.sql
var FS embed.FS
