package harbour

import (
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed db/*/migrations/*.sql
var embedMigrations embed.FS

type DatabaseArgs struct {
	Host     string
	Port     int
	DbName   string
	Username string
	Password string
	Schema   string
}

type SchemaType string

const (
	RootSchemaType        SchemaType = "root"
	MultitenantSchemaType SchemaType = "multitenant"
)

func (a *DatabaseArgs) ToDsn() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s search_path=%s sslmode=disable",
		a.Host, a.Port, a.DbName, a.Username, a.Password, a.Schema)
}

func (a *DatabaseArgs) Open() (*sql.DB, error) {
	return sql.Open("pgx", a.ToDsn())
}

func Migrate(db *sql.DB, schemaType SchemaType) error {
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Up(db, fmt.Sprintf("db/%s/migrations", schemaType))
}
