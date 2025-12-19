package tag

import (
    "encore.dev/storage/sqldb"
    "encore.app/tag/adapters/postgres"
    "encore.app/tag/service"
)

var (
    DB = sqldb.NewDatabase("tags", sqldb.DatabaseConfig{
        Migrations: "./migrations",
    })
    Repo = postgres.New(DB)
    Svc = service.New(Repo)
)
