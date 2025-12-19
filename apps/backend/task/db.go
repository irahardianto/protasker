package task

import "encore.dev/storage/sqldb"

var DB = sqldb.NewDatabase("tasks", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})
