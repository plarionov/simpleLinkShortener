package database

import (
	_ "embed"
	"fmt"

	"github.com/jmoiron/sqlx"
)

//go:embed ddl.sql
var DDL string

func ApplySchema(db *sqlx.DB) error {
	_, err := db.Exec(DDL)
	if err != nil {
		return fmt.Errorf("failed to apply schema: %w", err)
	}
	return nil
}
