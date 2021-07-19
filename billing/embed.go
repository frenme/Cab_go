package billing

import "embed"

//go:embed sql/*.sql
var Migrations embed.FS

const MigrationsDir = "sql"
