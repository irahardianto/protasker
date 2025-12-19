package list

import (
    "encore.dev/storage/sqldb"
    "encore.app/list/adapters/postgres"
    "encore.app/list/service"
)

var (
    DB = sqldb.NewDatabase("lists", sqldb.DatabaseConfig{
        Migrations: "./migrations",
    })
    Repo = postgres.New(DB)
    Svc = service.New(Repo)
)
