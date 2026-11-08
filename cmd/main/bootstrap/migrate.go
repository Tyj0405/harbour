package bootstrap

import (
	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database/migrate"
)

func GetRootMigrator(dbConfig env.DatabaseConfig) *migrate.RootMigrator {
	root, err := migrate.NewRoot(dbConfig)
	if err != nil {
		panic("Migrator failed to initialize.")
	}
	return root
}

func GetTenantMigrator(dbConfig env.DatabaseConfig, schema string) *migrate.TenantMigrator {
	tenant, err := migrate.NewTenant(dbConfig, schema)
	if err != nil {
		panic("Migrator failed to initialize.")
	}
	return tenant
}
