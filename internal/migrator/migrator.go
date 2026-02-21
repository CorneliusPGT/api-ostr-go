package migrator

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
	"github.com/pressly/goose"
)

func RunMigrations(dsn string) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return err
	}

	log.Println("Миграции успешно применились")
	return nil
}
