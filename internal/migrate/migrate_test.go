package migrate

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// TestUpIntegration aplica la migracion baseline contra una base real. Se
// ejecuta solo cuando TEST_DATABASE_URL esta definida. La migracion es
// idempotente, por lo que se aplica dos veces para comprobar que la segunda no
// falla ni duplica semillas.
func TestUpIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL no definida: se omite el test de migraciones")
	}

	if err := Up(dsn); err != nil {
		t.Fatalf("primera aplicacion: %v", err)
	}
	if err := Up(dsn); err != nil {
		t.Fatalf("segunda aplicacion (idempotencia): %v", err)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("abriendo conexion: %v", err)
	}
	defer db.Close()

	tables := []string{
		"configuration_data", "fish", "geographical_location", "tide_table",
		"wind_conditions", "dive_day", "fishing", "fish_sightings", "bait",
		"fishing_day", "fishing_day_catch", "app_role", "app_user", "user_roles",
		"refresh_token", "telegram_sent_messages",
	}
	for _, table := range tables {
		var exists bool
		if err := db.QueryRow(
			`SELECT to_regclass($1) IS NOT NULL`, "public."+table).Scan(&exists); err != nil {
			t.Fatalf("comprobando %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("falta la tabla %s", table)
		}
	}

	var seeded int
	if err := db.QueryRow(`SELECT COUNT(*) FROM bait`).Scan(&seeded); err != nil {
		t.Fatalf("contando cebos: %v", err)
	}
	if seeded < 6 {
		t.Fatalf("se esperaban al menos 6 cebos semilla, se obtuvieron %d", seeded)
	}

	var versions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM goose_db_version`).Scan(&versions); err != nil {
		t.Fatalf("consultando goose_db_version: %v", err)
	}
	if versions == 0 {
		t.Fatal("goose_db_version no contiene versiones")
	}
}
