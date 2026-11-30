// Package migrate aplica las migraciones SQL versionadas (goose) al arrancar.
package migrate

import (
	"database/sql"
	"fmt"
	"io/fs"
	"strings"

	// Driver pgx para database/sql (usado por goose).
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"deepdive-api/migrations"
)

// Up aplica todas las migraciones pendientes. En Fase 1 aún no hay SQL
// embebido; la migración única del esquema se añade en la Fase 7.
func Up(dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("abriendo conexión a la base de datos: %w", err)
	}
	defer db.Close()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configurando dialecto postgres: %w", err)
	}

	// En Fase 1 todavía no hay SQL embebido; goose devuelve error si no
	// encuentra migraciones, así que se omite hasta que Fase 7 añada el
	// 00001_baseline_schema.sql (D9).
	hasSQL, err := hasMigrationFiles()
	if err != nil {
		return err
	}
	if !hasSQL {
		return nil
	}

	if err := goose.Up(db, "."); err != nil {
		return fmt.Errorf("aplicando migraciones: %w", err)
	}
	return nil
}

func hasMigrationFiles() (bool, error) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return false, fmt.Errorf("leyendo migraciones embebidas: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			return true, nil
		}
	}
	return false, nil
}
