package user

import "encore.dev/storage/sqldb"

var DB = sqldb.NewDatabase("users", sqldb.DatabaseConfig{
	Migrations: "./migrations",
})
