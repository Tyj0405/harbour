package bootstrap

import (
	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database/migrate"
)

func RunRootMigration(dbConfig env.DatabaseConfig) {
	root, err := migrate.NewRoot(dbConfig)
	if err != nil {
		panic("Root migrator failed to initialize.")
	}
	defer func(root *migrate.RootMigrator) { _ = root.Close() }(root)

	if err := root.Up(); err != nil {
		panic("Root up failed to run.")
	}
}

func RunTenantMigration(dbConfig env.DatabaseConfig, schema string) {
	tenant, err := migrate.NewTenant(dbConfig, schema)
	if err != nil {
		panic("Tenant migrator failed to initialize.")
	}
	defer func(tenant *migrate.TenantMigrator) { _ = tenant.Close() }(tenant)

	if err := tenant.Up(); err != nil {
		panic("Tenant up on " + schema + " failed to run")
	}
}
