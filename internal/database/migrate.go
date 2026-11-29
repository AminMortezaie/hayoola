package database

import (
	"errors"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"net/url"
)

func Migrate(databaseURL, path string) error {
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	m, e := migrate.New(uri, databaseURL)
	if e != nil {
		return e
	}
	defer m.Close()
	e = m.Up()
	if errors.Is(e, migrate.ErrNoChange) {
		return nil
	}
	if e != nil {
		return fmt.Errorf("run database migrations: %w", e)
	}
	return nil
}
