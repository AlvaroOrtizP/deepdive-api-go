package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// Los tests de este archivo son de integracion: se ejecutan solo cuando
// TEST_DATABASE_URL apunta a una base PostgreSQL alcanzable. Sin la variable
// se omiten para que `go test ./...` siga siendo autosuficiente.
var (
	testPool *pgxpool.Pool
)

const schemaDir = "../../../parity/fixtures/schema"

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn != "" {
		ctx := context.Background()
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "no se pudo crear el pool de pruebas: %v\n", err)
			os.Exit(1)
		}
		if err := ensureSchema(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "no se pudo preparar el esquema de pruebas: %v\n", err)
			pool.Close()
			os.Exit(1)
		}
		testPool = pool
	}

	code := m.Run()
	if testPool != nil {
		testPool.Close()
	}
	os.Exit(code)
}

// ensureSchema aplica las migraciones copiadas en parity/fixtures/schema si la
// tabla principal no existe. Usa el protocolo simple para admitir scripts con
// varias sentencias.
func ensureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('public.fishing_day') IS NOT NULL`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}

	entries, err := os.ReadDir(schemaDir)
	if err != nil {
		return err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(schemaDir, entry.Name()))
		if err != nil {
			return err
		}
		if _, err := conn.Conn().PgConn().Exec(ctx, string(content)).ReadAll(); err != nil {
			return fmt.Errorf("aplicando %s: %w", entry.Name(), err)
		}
	}
	return nil
}

// newTestAdapters abre una transaccion por test, ajusta las secuencias, carga
// el grafo de datos propio y garantiza el rollback al terminar.
func newTestAdapters(t *testing.T) (*Adapters, pgx.Tx) {
	t.Helper()
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL no definida: se omiten los tests de integracion")
	}

	ctx := context.Background()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatalf("abriendo transaccion de prueba: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })

	bumpSequences(t)

	if _, err := tx.Conn().PgConn().Exec(ctx, seedSQL).ReadAll(); err != nil {
		t.Fatalf("insertando datos de prueba: %v", err)
	}
	return NewAdapters(tx), tx
}

var serialSequences = [][2]string{
	{"bait", "id"},
	{"configuration_data", "id"},
	{"dive_day", "dive_day_id"},
	{"fish", "id"},
	{"fishing", "id"},
	{"fishing_day", "fishing_day_id"},
	{"fishing_day_catch", "fishing_day_catch_id"},
	{"fish_sightings", "id"},
	{"geographical_location", "id"},
}

// bumpSequences adelanta las secuencias para que los inserts sin id explicito
// de los tests no colisionen con datos previos (por ejemplo el seed de
// paridad). El cambio de secuencia no es transaccional, pero solo adelanta
// valores y no altera filas.
func bumpSequences(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	for _, seq := range serialSequences {
		sql := fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%s', '%s'), 920000, true)`, seq[0], seq[1])
		if _, err := testPool.Exec(ctx, sql); err != nil {
			t.Fatalf("ajustando la secuencia de %s: %v", seq[0], err)
		}
	}
}

// seedSQL define un grafo propio e independiente del seed de paridad: sitio y
// anyo unicos (IT-RIA-9 / 2099) e identificadores altos (900001+).
const seedSQL = `
INSERT INTO geographical_location (id, name, site, id_windguru, latitude, longitude, zoom) VALUES
  (900001, 'IT-Ria-9', 'IT-RIA-9', 9001, 43.1000000, -8.1000000, 16.5),
  (900002, 'IT-Dock-9', 'IT-DOCK-9', 9002, 43.2000000, -8.2000000, 15.0);

INSERT INTO fish (id, name, site, first_sighting, first_last, start_season, end_season, first_life_warning) VALUES
  (900001, 'IT-Pez-9', 'IT-RIA-9', 'ENE', 'DIC', 'MAR', 'OCT', 'NO'),
  (900002, 'IT-Pez-10', 'IT-DOCK-9', 'FEB', 'NOV', 'ABR', 'SEP', 'SI');

INSERT INTO bait (id, name) VALUES (900001, 'IT-Cebo-9');

INSERT INTO tide_table (
  day, month, year, moon_phase, coefficient0h, coefficient12h,
  morning_high_tide_time, morning_high_tide_height,
  afternoon_high_tide_time, afternoon_high_tide_height,
  morning_low_tide_time, morning_low_tide_height,
  afternoon_low_tide_time, afternoon_low_tide_height, id_windguru
) VALUES
  (15, 6, 2099, 1, 50, 60, '06:00', '1.0', '12:00', '1.2', '00:00', '0.5', '18:00', '0.6', 9001),
  (16, 6, 2099, 2, 55, 65, '06:10', '1.1', '12:10', '1.3', '00:10', '0.6', '18:10', '0.7', 9002);

INSERT INTO wind_conditions (
  year, month, day, time_of_day, day_of_year, id_windguru,
  wind, wind_direction, wind_direction_nm, gusts_of_wind, wave_height,
  wave_period, wave_direction, wave_direction_nm, earth_temperature,
  water_temperature, condition_code, condition_description
) VALUES
  (2099, 6, 15, 0, 166, 9001, 10, 90, 'N', 15.5, 1.2, 8, 180, 'S', 18, 16, 1, 'Soleado'),
  (2099, 6, 15, 1, 166, 9001, 12, 95, 'N', 17.5, 1.4, 9, 185, 'S', 19, 17, 2, 'Nubes'),
  (2099, 6, 15, 2, 166, 9001, 14, 100, 'NE', 19.5, 1.6, 10, 190, 'SW', 20, 18, 3, 'Lluvia'),
  (2099, 6, 15, 0, 166, 9002, 11, 91, 'N', 16.5, 1.3, 8, 181, 'S', 18, 16, 1, 'Soleado'),
  (2098, 12, 31, 0, 365, 9003, 20, 270, 'W', 25.0, 2.0, 12, 300, 'NW', 10, 12, 4, 'Tormenta'),
  (2099, 1, 1, 0, 1, 9003, 21, 271, 'W', 26.0, 2.1, 13, 301, 'NW', 11, 13, 5, 'Tormenta'),
  (2099, 1, 2, 0, 2, 9003, 22, 272, 'W', 27.0, 2.2, 14, 302, 'NW', 12, 14, 6, 'Tormenta'),
  (2099, 4, 10, 0, 100, 9003, 23, 273, 'W', 28.0, 2.3, 15, 303, 'NW', 13, 15, 7, 'Fuera de rango');

INSERT INTO dive_day (
  dive_day_id, day, beginning, end_time, notes, year, month, assessment,
  id_geographic, presence_of_jellyfish, water_visibility, sea_background,
  fish_grass, presence_plastic, id_windguru
) VALUES
  (900001, 15, '08:00', '12:00', 'IT-buceo', 2099, 6, 4, 900001, 1, 2, 3, 4, 5, 9001),
  (900002, 16, '09:00', '13:00', NULL, 2099, 6, 3, 900002, 2, 3, 4, 5, 1, 9002),
  (900003, 1, '07:00', '11:00', NULL, 2099, 1, 2, 900001, 1, 1, 1, 1, 1, NULL),
  (900004, 2, '07:30', '11:30', NULL, 2099, 2, 5, 900001, 2, 2, 2, 2, 2, NULL);

INSERT INTO fishing (
  id, fish_id, notes, caught, weight, latitude, longitude, id_geographic,
  dive_day_id, sighting_time, latitude_img, longitude_img
) VALUES
  (900001, 900001, 'IT-captura', TRUE, 1.500, 43.1000000, -8.1000000, 900001,
   900001, '10:00', 43.1000000, -8.1000000);

INSERT INTO fish_sightings (id, fish_id, sighting_date) VALUES
  (900001, 900001, 'ENE'),
  (900002, 900001, 'MAR');

INSERT INTO fishing_day (
  fishing_day_id, day, month, year, notes, assessment, id_geographic,
  fishing_location_type, day_tide, month_tide, year_tide, id_windguru_tide,
  id_windguru_wind, beginning, end_time
) VALUES
  (900001, 15, 6, 2099, 'IT-pesca', 4, 900001, 'RIA', 15, 6, 2099, 9001, 9001, '08:00', '12:00'),
  (900002, 16, 6, 2099, 'IT-pesca-2', 3, 900002, 'DOCK', 16, 6, 2099, 9002, 9002, '09:00', '13:00'),
  (900003, NULL, NULL, NULL, 'IT-sin-fecha', NULL, 900001, 'SEA', NULL, NULL, NULL, NULL, NULL, '00:00', '00:00'),
  (900004, 1, 1, 2099, NULL, 1, 900001, 'RIA', NULL, NULL, NULL, NULL, NULL, '00:00', '00:00');

INSERT INTO fishing_day_catch (
  fishing_day_catch_id, fish_id, fishing_day_id, id_geographic, latitude,
  longitude, weight, sighting_time, caught, notes, latitude_img,
  longitude_img, id_bait
) VALUES
  (900001, 900001, 900001, 900001, 43.1000000, -8.1000000, 1.250, '10:30', TRUE,
   'IT-captura-dia', 43.1000000, -8.1000000, 900001),
  (900002, 900002, 900001, 900002, 43.2000000, -8.2000000, NULL, NULL, FALSE,
   NULL, 43.2000000, -8.2000000, 900001);

INSERT INTO configuration_data (id, id_windguru, ID_AEMET, active) VALUES
  (900001, 9001, 'IT-AEMET-9', TRUE),
  (900002, 9002, 'IT-AEMET-10', FALSE);
`

func mustNoErr(t *testing.T, err error, label string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: error inesperado: %v", label, err)
	}
}

func mustErrIs(t *testing.T, err error, target error, label string) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("%s: se esperaba %v, se obtuvo %v", label, target, err)
	}
}

// expectDBError ejecuta fn dentro de un savepoint. PostgreSQL aborta la
// transaccion completa ante un error, asi que el savepoint permite seguir
// usando la misma transaccion de test tras un error esperado.
func expectDBError(t *testing.T, tx pgx.Tx, target error, label string, fn func() error) {
	t.Helper()
	ctx := context.Background()
	sp, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("%s: abriendo savepoint: %v", label, err)
	}
	got := fn()
	if !errors.Is(got, target) {
		_ = sp.Rollback(ctx)
		t.Fatalf("%s: se esperaba %v, se obtuvo %v", label, target, got)
	}
	if err := sp.Rollback(ctx); err != nil {
		t.Fatalf("%s: revirtiendo savepoint: %v", label, err)
	}
}

func intValue(t *testing.T, p *int, label string) int {
	t.Helper()
	if p == nil {
		t.Fatalf("%s: se esperaba un entero, se obtuvo nil", label)
	}
	return *p
}

func strValue(t *testing.T, p *string, label string) string {
	t.Helper()
	if p == nil {
		t.Fatalf("%s: se esperaba una cadena, se obtuvo nil", label)
	}
	return *p
}

func floatValue(t *testing.T, p *float64, label string) float64 {
	t.Helper()
	if p == nil {
		t.Fatalf("%s: se esperaba un numero, se obtuvo nil", label)
	}
	return *p
}

func floatPtr(v float64) *float64 { return &v }

func names(dates []model.FishSightingModel) []string {
	out := make([]string, 0, len(dates))
	for _, d := range dates {
		out = append(out, d.SightingDate)
	}
	return out
}

func TestWithTxCommitAndRollback(t *testing.T) {
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL no definida: se omiten los tests de integracion")
	}

	ctx := context.Background()
	const commitID = 921001
	const rollbackID = 921002

	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), `DELETE FROM configuration_data WHERE id IN ($1, $2)`, commitID, rollbackID)
	})

	err := WithTx(ctx, testPool, func(q Querier) error {
		_, err := q.Exec(ctx,
			`INSERT INTO configuration_data (id, id_windguru, id_aemet, active) VALUES ($1, 9210, 'IT-TX-COMMIT', TRUE)`,
			commitID)
		return err
	})
	mustNoErr(t, err, "commit")

	var count int
	mustNoErr(t, testPool.QueryRow(ctx,
		`SELECT COUNT(*) FROM configuration_data WHERE id = $1`, commitID).Scan(&count), "consulta tras commit")
	if count != 1 {
		t.Fatalf("se esperaba 1 fila confirmada, se obtuvo %d", count)
	}

	sentinel := errors.New("rollback intencionado")
	err = WithTx(ctx, testPool, func(q Querier) error {
		if _, err := q.Exec(ctx,
			`INSERT INTO configuration_data (id, id_windguru, id_aemet, active) VALUES ($1, 9210, 'IT-TX-ROLLBACK', TRUE)`,
			rollbackID); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("se esperaba el error centinela, se obtuvo %v", err)
	}

	mustNoErr(t, testPool.QueryRow(ctx,
		`SELECT COUNT(*) FROM configuration_data WHERE id = $1`, rollbackID).Scan(&count), "consulta tras rollback")
	if count != 0 {
		t.Fatalf("se esperaba 0 filas tras el rollback, se obtuvo %d", count)
	}
}

func TestBaitAdapter(t *testing.T) {
	adapters, _ := newTestAdapters(t)

	baits, err := adapters.Baits.GetAllBaits()
	mustNoErr(t, err, "GetAllBaits")

	found := false
	for _, bait := range baits {
		if intValue(t, bait.ID, "bait.ID") == 900001 {
			found = true
			if got := strValue(t, bait.Name, "bait.Name"); got != "IT-Cebo-9" {
				t.Fatalf("nombre de cebo inesperado: %q", got)
			}
		}
	}
	if !found {
		t.Fatal("GetAllBaits no devolvio el cebo sembrado")
	}

	exists, err := adapters.Baits.ExistsByID(900001)
	mustNoErr(t, err, "ExistsByID existente")
	if !exists {
		t.Fatal("se esperaba que el cebo existiera")
	}

	exists, err = adapters.Baits.ExistsByID(999999)
	mustNoErr(t, err, "ExistsByID inexistente")
	if exists {
		t.Fatal("no se esperaba que el cebo existiera")
	}
}

func TestConfigurationAdapter(t *testing.T) {
	adapters, _ := newTestAdapters(t)
	repo := adapters.Configurations

	got, err := repo.GetByID(900001)
	mustNoErr(t, err, "GetByID existente")
	if intValue(t, got.ID, "config.ID") != 900001 {
		t.Fatalf("id inesperado: %v", got.ID)
	}
	if !got.Active {
		t.Fatal("se esperaba active=true")
	}
	if intValue(t, got.IDWindguru, "config.IDWindguru") != 9001 {
		t.Fatal("idWindguru inesperado")
	}
	if strValue(t, got.IDAemet, "config.IDAemet") != "IT-AEMET-9" {
		t.Fatal("idAemet inesperado")
	}

	_, err = repo.GetByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "GetByID inexistente")

	page, err := repo.FindAll(model.PageRequest{Page: 0, Size: 10, SortBy: "id", SortDirection: "desc"})
	mustNoErr(t, err, "FindAll desc")
	if page.TotalElements < 2 || len(page.Content) < 2 {
		t.Fatalf("se esperaban al menos 2 configuraciones, se obtuvo %+v", page)
	}
	if intValue(t, page.Content[0].ID, "primera config") != 900002 {
		t.Fatalf("orden descendente inesperado: %v", page.Content[0].ID)
	}

	for _, sortBy := range []string{"", "active", "idAemet", "idWindguru"} {
		if _, err := repo.FindAll(model.PageRequest{Page: 0, Size: 10, SortBy: sortBy, SortDirection: "asc"}); err != nil {
			t.Fatalf("FindAll sortBy=%q: %v", sortBy, err)
		}
	}

	_, err = repo.FindAll(model.PageRequest{Page: 0, Size: 10, SortBy: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindAll sortBy invalido")

	_, err = repo.FindAll(model.PageRequest{Page: 0, Size: 10, SortDirection: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindAll direccion invalida")

	paged, err := repo.FindAll(model.PageRequest{Page: 0, Size: 1, SortBy: "id", SortDirection: "asc"})
	mustNoErr(t, err, "FindAll paginado")
	if len(paged.Content) != 1 || paged.TotalPages != paged.TotalElements {
		t.Fatalf("paginacion inesperada: %+v", paged)
	}

	saved, err := repo.Save(model.ConfigurationModel{Active: true, IDWindguru: intPtr(9301), IDAemet: strPtr("IT-NEW-9")})
	mustNoErr(t, err, "Save sin id")
	if saved.ID == nil {
		t.Fatal("Save deberia devolver un id")
	}
	if strValue(t, saved.IDAemet, "config guardada") != "IT-NEW-9" {
		t.Fatal("idAemet guardado inesperado")
	}

	inserted, err := repo.Save(model.ConfigurationModel{
		ID: intPtr(900003), Active: true, IDWindguru: intPtr(9302), IDAemet: strPtr("IT-EXPLICIT-9"),
	})
	mustNoErr(t, err, "Save con id")
	if intValue(t, inserted.ID, "config explicita") != 900003 {
		t.Fatal("id explicito inesperado")
	}

	upserted, err := repo.Save(model.ConfigurationModel{
		ID: intPtr(900003), Active: false, IDWindguru: intPtr(9303), IDAemet: strPtr("IT-EXPLICIT-9b"),
	})
	mustNoErr(t, err, "Save upsert")
	if upserted.Active || strValue(t, upserted.IDAemet, "config upsert") != "IT-EXPLICIT-9b" {
		t.Fatalf("upsert inesperado: %+v", upserted)
	}

	updated, err := repo.Update(900001, model.ConfigurationModel{Active: false, IDWindguru: intPtr(9001), IDAemet: strPtr("IT-AEMET-9b")})
	mustNoErr(t, err, "Update existente")
	if updated.Active || strValue(t, updated.IDAemet, "config actualizada") != "IT-AEMET-9b" {
		t.Fatalf("update inesperado: %+v", updated)
	}

	_, err = repo.Update(999999, model.ConfigurationModel{IDAemet: strPtr("X")})
	mustErrIs(t, err, errs.ErrNotFound, "Update inexistente")

	hasRecords, err := repo.HasDiveOrFishingDayRecords(9001)
	mustNoErr(t, err, "HasDiveOrFishingDayRecords 9001")
	if !hasRecords {
		t.Fatal("se esperaban registros para el idWindguru 9001")
	}

	hasRecords, err = repo.HasDiveOrFishingDayRecords(9002)
	mustNoErr(t, err, "HasDiveOrFishingDayRecords 9002")
	if !hasRecords {
		t.Fatal("se esperaban registros para el idWindguru 9002")
	}

	hasRecords, err = repo.HasDiveOrFishingDayRecords(954321)
	mustNoErr(t, err, "HasDiveOrFishingDayRecords sin registros")
	if hasRecords {
		t.Fatal("no se esperaban registros")
	}

	hasRecords, err = repo.HasDiveOrFishingDayRecords(0)
	mustNoErr(t, err, "HasDiveOrFishingDayRecords cero")
	if hasRecords {
		t.Fatal("idWindguru 0 no debe tener registros")
	}

	mustNoErr(t, repo.DeleteByID(intValue(t, saved.ID, "config a borrar")), "DeleteByID existente")
	mustErrIs(t, repo.DeleteByID(intValue(t, saved.ID, "config a borrar")), errs.ErrNotFound, "DeleteByID repetido")
	mustErrIs(t, repo.DeleteByID(999999), errs.ErrNotFound, "DeleteByID inexistente")
}

func TestGeographicalLocationAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.GeographicalLocation

	got, err := repo.FindByID(900001)
	mustNoErr(t, err, "FindByID existente")
	if got.Name != "IT-Ria-9" || got.Site != "IT-RIA-9" {
		t.Fatalf("ubicacion inesperada: %+v", got)
	}
	if intValue(t, got.IDWindguru, "geo.IDWindguru") != 9001 {
		t.Fatal("idWindguru inesperado")
	}
	if floatValue(t, got.Latitude, "geo.Latitude") != 43.1 {
		t.Fatal("latitud inesperada")
	}
	if floatValue(t, got.Zoom, "geo.Zoom") != 16.5 {
		t.Fatal("zoom inesperado")
	}

	_, err = repo.FindByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "FindByID inexistente")

	byName, err := repo.FindByNameAndSite("IT-Ria-9", "IT-RIA-9")
	mustNoErr(t, err, "FindByNameAndSite existente")
	if byName == nil || intValue(t, byName.ID, "geo por nombre") != 900001 {
		t.Fatalf("ubicacion por nombre inesperada: %+v", byName)
	}

	missing, err := repo.FindByNameAndSite("IT-Nada-9", "IT-RIA-9")
	mustNoErr(t, err, "FindByNameAndSite inexistente")
	if missing != nil {
		t.Fatalf("se esperaba nil, se obtuvo %+v", missing)
	}

	all, err := repo.FindAll()
	mustNoErr(t, err, "FindAll")
	if len(all) < 2 {
		t.Fatalf("se esperaban al menos 2 ubicaciones, se obtuvo %d", len(all))
	}

	created, err := repo.Save(model.GeographicalLocationModel{
		Name: "IT-New-9", Site: "IT-NEW-9", IDWindguru: intPtr(9309),
		Latitude: floatPtr(43.3), Longitude: floatPtr(-8.3), Zoom: floatPtr(14.0),
	})
	mustNoErr(t, err, "Save sin id")
	if created.ID == nil {
		t.Fatal("Save deberia devolver un id")
	}

	expectDBError(t, tx, errs.ErrIntegrity, "Save sin idWindguru", func() error {
		_, err := repo.Save(model.GeographicalLocationModel{
			Name: "IT-Sin-Windguru-9", Site: "IT-NEW-9", Latitude: floatPtr(43.3), Longitude: floatPtr(-8.3),
		})
		return err
	})

	updated, err := repo.Save(model.GeographicalLocationModel{
		ID: intPtr(900001), Name: "IT-Ria-9b", Site: "IT-RIA-9", IDWindguru: intPtr(9001),
		Latitude: floatPtr(43.1), Longitude: floatPtr(-8.1), Zoom: floatPtr(16.5),
	})
	mustNoErr(t, err, "Save con id")
	if updated.Name != "IT-Ria-9b" {
		t.Fatalf("nombre actualizado inesperado: %q", updated.Name)
	}

	_, err = repo.Save(model.GeographicalLocationModel{
		ID: intPtr(999999), Name: "IT-Nada-9", Site: "IT-RIA-9", IDWindguru: intPtr(9001),
		Latitude: floatPtr(43.1), Longitude: floatPtr(-8.1),
	})
	mustErrIs(t, err, errs.ErrNotFound, "Save con id inexistente")

	expectDBError(t, tx, errs.ErrIntegrity, "DeleteByID con referencias", func() error {
		return repo.DeleteByID(900001)
	})
	mustNoErr(t, repo.DeleteByID(intValue(t, created.ID, "geo a borrar")), "DeleteByID existente")
	mustErrIs(t, repo.DeleteByID(999999), errs.ErrNotFound, "DeleteByID inexistente")
}

func sampleFishDates() model.FishDates {
	return model.FishDates{
		FirstSighting:    strPtr("ENE"),
		FirstLast:        strPtr("DIC"),
		StartSeason:      strPtr("MAR"),
		EndSeason:        strPtr("OCT"),
		FirstLifeWarning: strPtr("NO"),
	}
}

func TestFishAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.Fish

	all, err := repo.GetAllFishList()
	mustNoErr(t, err, "GetAllFishList")
	if len(all) < 2 {
		t.Fatalf("se esperaban al menos 2 peces, se obtuvo %d", len(all))
	}

	got, err := repo.GetByID(900001)
	mustNoErr(t, err, "GetByID existente")
	if got.Name != "IT-Pez-9" || got.Site != "IT-RIA-9" {
		t.Fatalf("pez inesperado: %+v", got)
	}
	if strValue(t, got.FirstSighting, "fish.FirstSighting") != "ENE" {
		t.Fatal("firstSighting inesperado")
	}

	_, err = repo.GetByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "GetByID inexistente")

	created, err := repo.Save(model.FishModel{Name: "IT-Nuevo-9", Site: "IT-RIA-9", FishDates: sampleFishDates()})
	mustNoErr(t, err, "Save sin id")
	if created.ID == nil {
		t.Fatal("Save deberia devolver un id")
	}

	expectDBError(t, tx, errs.ErrDuplicateFish, "Save duplicado", func() error {
		_, err := repo.Save(model.FishModel{Name: "IT-Pez-9", Site: "IT-RIA-9", FishDates: sampleFishDates()})
		return err
	})

	expectDBError(t, tx, errs.ErrIntegrity, "Save sin firstSighting", func() error {
		_, err := repo.Save(model.FishModel{
			Name: "IT-Sin-Fecha-9", Site: "IT-RIA-9",
			FishDates: model.FishDates{
				FirstLast: strPtr("DIC"), StartSeason: strPtr("MAR"),
				EndSeason: strPtr("OCT"), FirstLifeWarning: strPtr("NO"),
			},
		})
		return err
	})

	upserted, err := repo.Save(model.FishModel{
		ID: intPtr(900002), Name: "IT-Pez-10b", Site: "IT-DOCK-9", FishDates: sampleFishDates(),
	})
	mustNoErr(t, err, "Save con id")
	if upserted.Name != "IT-Pez-10b" {
		t.Fatalf("nombre inesperado tras upsert: %q", upserted.Name)
	}

	updated, err := repo.Update(model.FishModel{
		ID: intPtr(900001), Name: "IT-Pez-9b", Site: "IT-RIA-9",
		FishDates: model.FishDates{
			FirstSighting: strPtr("FEB"), FirstLast: strPtr("NOV"),
			StartSeason: strPtr("ABR"), EndSeason: strPtr("SEP"),
			FirstLifeWarning: strPtr("SI"),
		},
	})
	mustNoErr(t, err, "Update existente")
	if updated.Name != "IT-Pez-9b" || strValue(t, updated.FirstSighting, "fish actualizado") != "FEB" {
		t.Fatalf("update inesperado: %+v", updated)
	}

	_, err = repo.Update(model.FishModel{Name: "IT-Sin-Id", Site: "IT-RIA-9"})
	mustErrIs(t, err, errs.ErrNotFound, "Update sin id")

	_, err = repo.Update(model.FishModel{ID: intPtr(999999), Name: "IT-Nada-9", Site: "IT-RIA-9"})
	mustErrIs(t, err, errs.ErrNotFound, "Update inexistente")

	details, err := repo.GetFishDetailsByID(900001)
	mustNoErr(t, err, "GetFishDetailsByID")
	if len(details.FishingList) != 1 {
		t.Fatalf("se esperaba 1 localizacion de pesca, se obtuvo %d", len(details.FishingList))
	}
	if floatValue(t, details.FishingList[0].Latitude, "detalle latitud") != 43.1 {
		t.Fatal("latitud de pesca inesperada")
	}

	exists, err := repo.ExistsByNameAndSite("IT-Pez-9b", "IT-RIA-9")
	mustNoErr(t, err, "ExistsByNameAndSite existente")
	if !exists {
		t.Fatal("se esperaba que el pez existiera")
	}

	exists, err = repo.ExistsByNameAndSite("IT-Pez-9b", "IT-DOCK-9")
	mustNoErr(t, err, "ExistsByNameAndSite inexistente")
	if exists {
		t.Fatal("no se esperaba que el pez existiera")
	}
}

func TestFishSightingAdapter(t *testing.T) {
	adapters, _ := newTestAdapters(t)
	repo := adapters.Sightings

	saved, err := repo.Save(model.FishSightingModel{FishID: 900001, SightingDate: "JUN"})
	mustNoErr(t, err, "Save")
	if saved.ID == nil {
		t.Fatal("Save deberia devolver un id")
	}

	sightings, err := repo.FindByFishIDOrderBySightingDateAsc(900001)
	mustNoErr(t, err, "FindByFishIDOrderBySightingDateAsc")
	if len(sightings) != 3 {
		t.Fatalf("se esperaban 3 avistamientos, se obtuvieron %d", len(sightings))
	}
	dates := names(sightings)
	for i := 1; i < len(dates); i++ {
		if dates[i-1] > dates[i] {
			t.Fatalf("avistamientos desordenados: %v", dates)
		}
	}
	if dates[0] != "ENE" || dates[1] != "JUN" || dates[2] != "MAR" {
		t.Fatalf("fechas inesperadas: %v", dates)
	}

	found, err := repo.FindByFishIDAndSightingDate(900001, "ENE")
	mustNoErr(t, err, "FindByFishIDAndSightingDate existente")
	if found == nil || intValue(t, found.ID, "avistamiento") != 900001 {
		t.Fatalf("avistamiento inesperado: %+v", found)
	}

	missing, err := repo.FindByFishIDAndSightingDate(900001, "ZZZ")
	mustNoErr(t, err, "FindByFishIDAndSightingDate inexistente")
	if missing != nil {
		t.Fatalf("se esperaba nil, se obtuvo %+v", missing)
	}

	mustNoErr(t, repo.DeleteByID(900001), "DeleteByID existente")
	missing, err = repo.FindByFishIDAndSightingDate(900001, "ENE")
	mustNoErr(t, err, "FindByFishIDAndSightingDate tras borrado")
	if missing != nil {
		t.Fatalf("se esperaba nil tras borrar, se obtuvo %+v", missing)
	}

	mustNoErr(t, repo.DeleteByID(999999), "DeleteByID inexistente")
}

func TestTideTableAdapter(t *testing.T) {
	adapters, _ := newTestAdapters(t)

	got, err := adapters.TideTables.FindByID(model.TideTableIDModel{Day: 15, Month: 6, Year: 2099, IDWindguru: 9001})
	mustNoErr(t, err, "FindByID existente")
	if intValue(t, got.Coefficient0H, "coefficient0H") != 50 || intValue(t, got.Coefficient12H, "coefficient12H") != 60 {
		t.Fatalf("coeficientes inesperados: %+v", got)
	}
	if strValue(t, got.MorningHighTideTime, "morningHighTideTime") != "06:00" {
		t.Fatal("hora de marea inesperada")
	}

	_, err = adapters.TideTables.FindByID(model.TideTableIDModel{Day: 15, Month: 6, Year: 2099, IDWindguru: 9999})
	mustErrIs(t, err, errs.ErrNotFound, "FindByID inexistente")
}

func TestWindConditionsAdapter(t *testing.T) {
	adapters, _ := newTestAdapters(t)
	repo := adapters.WindConditions

	sameDay := model.GetDataWeekRequestModel{
		FromYear: intPtr(2099), FromMonth: intPtr(6), FromDay: intPtr(15),
		ToYear: intPtr(2099), ToMonth: intPtr(6), ToDay: intPtr(15),
		IDWindguru: intPtr(9001),
	}

	page, err := repo.GetDeepDiveDataByDays(sameDay, false)
	mustNoErr(t, err, "mismo anyo")
	if page.TotalElements != 3 || len(page.Content) != 3 {
		t.Fatalf("se esperaban 3 filas, se obtuvo %+v", page)
	}
	for i, row := range page.Content {
		if intValue(t, row.Time, "wind.Time") != i {
			t.Fatalf("orden inesperado en la fila %d: %v", i, row.Time)
		}
		if intValue(t, row.DayOfYear, "wind.DayOfYear") != 166 {
			t.Fatalf("dia del anyo inesperado: %v", row.DayOfYear)
		}
	}
	if floatValue(t, page.Content[0].WindDirection, "wind.WindDirection") != 90 {
		t.Fatal("direccion del viento inesperada")
	}
	if page.Content[0].GustsOfWind != 15.5 || page.Content[0].WaveHeight != 1.2 {
		t.Fatalf("valores inesperados: %+v", page.Content[0])
	}

	odd, err := repo.GetDeepDiveDataByDays(sameDay, true)
	mustNoErr(t, err, "solo impares")
	if odd.TotalElements != 1 || len(odd.Content) != 1 {
		t.Fatalf("se esperaba 1 fila impar, se obtuvo %+v", odd)
	}
	if intValue(t, odd.Content[0].Time, "wind impar") != 1 {
		t.Fatal("hora impar inesperada")
	}

	crossYear := model.GetDataWeekRequestModel{
		FromYear: intPtr(2098), FromMonth: intPtr(12), FromDay: intPtr(31),
		ToYear: intPtr(2099), ToMonth: intPtr(1), ToDay: intPtr(2),
		IDWindguru: intPtr(9003),
	}
	cross, err := repo.GetDeepDiveDataByDays(crossYear, false)
	mustNoErr(t, err, "anyos distintos")
	if cross.TotalElements != 3 || len(cross.Content) != 3 {
		t.Fatalf("se esperaban 3 filas entre anyos, se obtuvo %+v", cross)
	}
	if intValue(t, cross.Content[0].Year, "cross.Year") != 2098 ||
		intValue(t, cross.Content[1].Year, "cross.Year") != 2099 ||
		intValue(t, cross.Content[2].DayOfYear, "cross.DayOfYear") != 2 {
		t.Fatalf("rango entre anyos inesperado: %+v", cross.Content)
	}

	_, err = repo.GetDeepDiveDataByDays(model.GetDataWeekRequestModel{}, false)
	mustErrIs(t, err, errs.ErrInvalidWindData, "entrada incompleta")

	sameDay.Page = intPtr(0)
	sameDay.Size = intPtr(2)
	first, err := repo.GetDeepDiveDataByDays(sameDay, false)
	mustNoErr(t, err, "paginacion pagina 0")
	if len(first.Content) != 2 || first.TotalElements != 3 || first.TotalPages != 2 {
		t.Fatalf("paginacion inesperada: %+v", first)
	}

	sameDay.Page = intPtr(1)
	second, err := repo.GetDeepDiveDataByDays(sameDay, false)
	mustNoErr(t, err, "paginacion pagina 1")
	if len(second.Content) != 1 || second.TotalElements != 3 || second.TotalPages != 2 {
		t.Fatalf("paginacion inesperada: %+v", second)
	}
}

func TestDiveDayAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.DiveDays

	got, err := repo.FindByID(900001)
	mustNoErr(t, err, "FindByID existente")
	if intValue(t, got.ID, "dive.ID") != 900001 || got.Day != 15 || got.Assessment != 4 {
		t.Fatalf("dia de buceo inesperado: %+v", got)
	}
	if got.Beginning != "08:00" || got.End != "12:00" {
		t.Fatalf("horario inesperado: %q-%q", got.Beginning, got.End)
	}
	if got.GeographicalLocation == nil || got.GeographicalLocation.Name != "IT Ria 9" {
		t.Fatalf("ubicacion inesperada: %+v", got.GeographicalLocation)
	}
	if got.TideTable == nil || intValue(t, got.TideTable.Coefficient0H, "marea") != 50 {
		t.Fatalf("marea inesperada: %+v", got.TideTable)
	}
	if len(got.FishingList) != 1 {
		t.Fatalf("se esperaba 1 pesca, se obtuvo %d", len(got.FishingList))
	}
	if got.FishingList[0].IDDiveDay != nil {
		t.Fatal("el mapper deja idDiveDay a nil")
	}
	if strValue(t, got.FishingList[0].Name, "pesca.Name") != "IT Pez 9" {
		t.Fatal("nombre de pesca inesperado")
	}

	_, err = repo.FindByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "FindByID inexistente")

	createdID, err := repo.Save(model.InCreateDailyDivingModel{
		Day: 3, Beginning: "07-00", End: "11-00", Notes: strPtr("IT-buceo-nuevo"),
		Year: 2099, Month: 7, Assessment: 5,
		Jellyfish: 1, Visibility: 2, SeaBackground: 3, FishGrass: 4, PresencePlastic: 5,
		GeographicalLocation: &model.GeographicalLocationModel{ID: intPtr(900001)},
	}, model.TideTableModel{})
	mustNoErr(t, err, "Save")

	stored, err := repo.FindByID(createdID)
	mustNoErr(t, err, "FindByID tras Save")
	if stored.Beginning != "07 00" || strValue(t, stored.Notes, "notes") != "IT buceo nuevo" {
		t.Fatalf("el Save deberia aplicar removeDashes: %q / %q", stored.Beginning, strValue(t, stored.Notes, "notes"))
	}

	// Se elimina para que los listados posteriores solo vean el grafo fijo.
	mustNoErr(t, repo.DeleteByID(createdID), "limpieza del dia creado")

	expectDBError(t, tx, errs.ErrIntegrity, "Save sin ubicacion", func() error {
		_, err := repo.Save(model.InCreateDailyDivingModel{
			Day: 4, Beginning: "07:00", End: "11:00",
			Year: 2099, Month: 7, Assessment: 5,
			Jellyfish: 1, Visibility: 2, SeaBackground: 3, FishGrass: 4, PresencePlastic: 5,
		}, model.TideTableModel{})
		return err
	})

	updatedID, err := repo.Update(model.InUpdateDailyDivingModel{
		ID: intPtr(900001), Day: 15, Beginning: "08-30", End: "12-30",
		Notes: strPtr("IT-nota"), Year: 2099, Month: 6, Assessment: 4,
		Jellyfish: 2, Visibility: 3, SeaBackground: 4, FishGrass: 5, PresencePlastic: 1,
	}, model.TideTableModel{})
	mustNoErr(t, err, "Update")
	if updatedID != 900001 {
		t.Fatalf("id actualizado inesperado: %d", updatedID)
	}

	var rawBeginning, rawNotes string
	mustNoErr(t, tx.QueryRow(context.Background(),
		`SELECT beginning, notes FROM dive_day WHERE dive_day_id = $1`, 900001).Scan(&rawBeginning, &rawNotes),
		"consulta directa tras Update")
	if rawBeginning != "08-30" || rawNotes != "IT-nota" {
		t.Fatalf("Update no debe aplicar removeDashes: %q / %q", rawBeginning, rawNotes)
	}

	_, err = repo.Update(model.InUpdateDailyDivingModel{Day: 1}, model.TideTableModel{})
	mustErrIs(t, err, errs.ErrNotFound, "Update sin id")

	_, err = repo.Update(model.InUpdateDailyDivingModel{ID: intPtr(999999), Day: 1}, model.TideTableModel{})
	mustErrIs(t, err, errs.ErrNotFound, "Update inexistente")

	page, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "id"})
	mustNoErr(t, err, "FindByFilters")
	if page.TotalElements != 3 || len(page.Content) != 3 {
		t.Fatalf("se esperaban 3 dias del sitio, se obtuvo %+v", page)
	}
	for i, want := range []int{900001, 900003, 900004} {
		if intValue(t, page.Content[i].ID, "listado") != want {
			t.Fatalf("orden inesperado en posicion %d: %v", i, page.Content[i].ID)
		}
	}

	byAssessment, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "assessment"})
	mustNoErr(t, err, "FindByFilters assessment")
	for i, want := range []int{900003, 900001, 900004} {
		if intValue(t, byAssessment.Content[i].ID, "assessment") != want {
			t.Fatalf("orden por assessment inesperado en %d: %v", i, byAssessment.Content[i].ID)
		}
	}

	byDate, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "fecha"})
	mustNoErr(t, err, "FindByFilters fecha")
	for i, want := range []int{900003, 900004, 900001} {
		if intValue(t, byDate.Content[i].ID, "fecha") != want {
			t.Fatalf("orden por fecha inesperado en %d: %v", i, byDate.Content[i].ID)
		}
	}

	desc, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "id", SortDirection: "desc"})
	mustNoErr(t, err, "FindByFilters desc")
	for i, want := range []int{900004, 900003, 900001} {
		if intValue(t, desc.Content[i].ID, "desc") != want {
			t.Fatalf("orden descendente inesperado en %d: %v", i, desc.Content[i].ID)
		}
	}

	all, err := repo.FindByFilters("", model.PageRequest{Page: 0, Size: 10, SortBy: "id"})
	mustNoErr(t, err, "FindByFilters sin filtro")
	if all.TotalElements < 4 {
		t.Fatalf("se esperaban al menos 4 dias, se obtuvo %d", all.TotalElements)
	}

	firstPage, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 2, SortBy: "id"})
	mustNoErr(t, err, "FindByFilters paginado")
	if len(firstPage.Content) != 2 || firstPage.TotalElements != 3 || firstPage.TotalPages != 2 {
		t.Fatalf("paginacion inesperada: %+v", firstPage)
	}

	_, err = repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindByFilters sortBy invalido")

	_, err = repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortDirection: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindByFilters direccion invalida")

	byYear, err := repo.FindByYear(2099)
	mustNoErr(t, err, "FindByYear")
	if len(byYear) < 4 {
		t.Fatalf("se esperaban al menos 4 dias para 2099, se obtuvo %d", len(byYear))
	}
	for i := 1; i < len(byYear); i++ {
		if intValue(t, byYear[i-1].ID, "byYear") >= intValue(t, byYear[i].ID, "byYear") {
			t.Fatalf("FindByYear no esta ordenado por id: %v", byYear)
		}
	}

	hasFishing, err := repo.HasFishingRecords(900001)
	mustNoErr(t, err, "HasFishingRecords existente")
	if !hasFishing {
		t.Fatal("se esperaban pescas para el dia 900001")
	}

	hasFishing, err = repo.HasFishingRecords(900002)
	mustNoErr(t, err, "HasFishingRecords sin pescas")
	if hasFishing {
		t.Fatal("no se esperaban pescas para el dia 900002")
	}

	expectDBError(t, tx, errs.ErrIntegrity, "DeleteByID con pescas", func() error {
		return repo.DeleteByID(900001)
	})
	mustNoErr(t, repo.DeleteByID(900002), "DeleteByID existente")
	mustErrIs(t, repo.DeleteByID(999999), errs.ErrNotFound, "DeleteByID inexistente")
}

func TestFishingDayAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.FishingDays

	got, err := repo.FindByID(900001)
	mustNoErr(t, err, "FindByID existente")
	if intValue(t, got.ID, "fishingDay.ID") != 900001 || got.Assessment != 4 {
		t.Fatalf("dia de pesca inesperado: %+v", got)
	}
	if got.Beginning != "08:00" || got.End != "12:00" || got.FishingLocationType != "RIA" {
		t.Fatalf("datos inesperados: %+v", got)
	}
	if got.GeographicalLocation == nil || got.GeographicalLocation.Name != "IT Ria 9" {
		t.Fatalf("ubicacion inesperada: %+v", got.GeographicalLocation)
	}
	if got.TideTable == nil || intValue(t, got.TideTable.Coefficient0H, "marea") != 50 {
		t.Fatalf("marea inesperada: %+v", got.TideTable)
	}
	if len(got.Catches) != 2 {
		t.Fatalf("se esperaban 2 capturas, se obtuvieron %d", len(got.Catches))
	}
	if got.Catches[0].IDFishingDay != nil || got.Catches[0].IDBait != nil || got.Catches[0].BaitName != nil {
		t.Fatal("el mapper de FindByID deja idFishingDay, idBait y baitName a nil")
	}
	if strValue(t, got.Catches[0].Name, "captura.Name") != "IT Pez 9" {
		t.Fatal("nombre de captura inesperado")
	}

	empty, err := repo.FindByID(900003)
	mustNoErr(t, err, "FindByID sin fecha")
	if empty.Day != 0 || empty.Month != 0 || empty.Year != 0 || empty.Assessment != 0 {
		t.Fatalf("los nulos deberian convertirse en cero: %+v", empty)
	}
	if empty.TideTable != nil {
		t.Fatal("no se esperaba marea")
	}
	if len(empty.Catches) != 0 {
		t.Fatalf("no se esperaban capturas, se obtuvieron %d", len(empty.Catches))
	}

	_, err = repo.FindByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "FindByID inexistente")

	createdID, err := repo.Save(model.InCreateFishingDayModel{
		Day: 15, Month: 6, Year: 2099, Beginning: "08-15", End: "12-15",
		Notes: strPtr("IT-pesca-nueva"), Assessment: 4, FishingLocationType: "RIA",
		GeographicalLocation: &model.GeographicalLocationModel{ID: intPtr(900001), IDWindguru: intPtr(9001)},
	}, model.TideTableModel{
		Day: intPtr(15), Month: intPtr(6), Year: intPtr(2099), IDWindguru: intPtr(9001),
	})
	mustNoErr(t, err, "Save")

	var (
		dayTide, monthTide, yearTide, idWindguruTide, idWindguruWind, idGeographic int
		beginning, notes                                                           string
	)
	mustNoErr(t, tx.QueryRow(context.Background(), `
		SELECT day_tide, month_tide, year_tide, id_windguru_tide, id_windguru_wind,
		       id_geographic, beginning, notes
		FROM fishing_day WHERE fishing_day_id = $1`, createdID).Scan(
		&dayTide, &monthTide, &yearTide, &idWindguruTide, &idWindguruWind,
		&idGeographic, &beginning, &notes), "consulta directa tras Save")
	if dayTide != 15 || monthTide != 6 || yearTide != 2099 || idWindguruTide != 9001 {
		t.Fatalf("columnas de marea inesperadas: %d/%d/%d/%d", dayTide, monthTide, yearTide, idWindguruTide)
	}
	if idWindguruWind != 9001 || idGeographic != 900001 {
		t.Fatalf("columnas de sitio inesperadas: %d/%d", idWindguruWind, idGeographic)
	}
	if beginning != "08 15" || notes != "IT pesca nueva" {
		t.Fatalf("el Save deberia aplicar removeDashes: %q / %q", beginning, notes)
	}

	// Se elimina para que los listados posteriores solo vean el grafo fijo.
	mustNoErr(t, repo.DeleteByID(createdID), "limpieza del dia creado")

	expectDBError(t, tx, errs.ErrIntegrity, "Save sin ubicacion", func() error {
		_, err := repo.Save(model.InCreateFishingDayModel{
			Day: 1, Month: 1, Year: 2099, Beginning: "00:00", End: "00:00",
			Assessment: 1, FishingLocationType: "RIA",
		}, model.TideTableModel{})
		return err
	})

	page, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "id"})
	mustNoErr(t, err, "FindByFilters")
	if page.TotalElements != 3 || len(page.Content) != 3 {
		t.Fatalf("se esperaban 3 dias del sitio, se obtuvo %+v", page)
	}
	for i, want := range []int{900001, 900003, 900004} {
		if intValue(t, page.Content[i].ID, "listado") != want {
			t.Fatalf("orden inesperado en posicion %d: %v", i, page.Content[i].ID)
		}
	}
	nullRow := page.Content[1]
	if strValue(t, nullRow.Date, "fecha nula") != "null/null/null" {
		t.Fatalf("fecha nula inesperada: %q", strValue(t, nullRow.Date, "fecha nula"))
	}
	if nullRow.Assessment != nil {
		t.Fatalf("assessment nulo inesperado: %v", nullRow.Assessment)
	}

	byAssessment, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "assessment"})
	mustNoErr(t, err, "FindByFilters assessment")
	for i, want := range []int{900004, 900001, 900003} {
		if intValue(t, byAssessment.Content[i].ID, "assessment") != want {
			t.Fatalf("orden por assessment inesperado en %d: %v", i, byAssessment.Content[i].ID)
		}
	}

	byDate, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "fecha"})
	mustNoErr(t, err, "FindByFilters fecha")
	for i, want := range []int{900004, 900001, 900003} {
		if intValue(t, byDate.Content[i].ID, "fecha") != want {
			t.Fatalf("orden por fecha inesperado en %d: %v", i, byDate.Content[i].ID)
		}
	}

	desc, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "id", SortDirection: "desc"})
	mustNoErr(t, err, "FindByFilters desc")
	for i, want := range []int{900004, 900003, 900001} {
		if intValue(t, desc.Content[i].ID, "desc") != want {
			t.Fatalf("orden descendente inesperado en %d: %v", i, desc.Content[i].ID)
		}
	}

	firstPage, err := repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 2, SortBy: "id"})
	mustNoErr(t, err, "FindByFilters paginado")
	if len(firstPage.Content) != 2 || firstPage.TotalElements != 3 || firstPage.TotalPages != 2 {
		t.Fatalf("paginacion inesperada: %+v", firstPage)
	}

	_, err = repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortBy: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindByFilters sortBy invalido")

	_, err = repo.FindByFilters("IT-RIA-9", model.PageRequest{Page: 0, Size: 10, SortDirection: "nope"})
	mustErrIs(t, err, errs.ErrInvalidData, "FindByFilters direccion invalida")

	byYear, err := repo.FindByYear(2099)
	mustNoErr(t, err, "FindByYear")
	if len(byYear) < 3 {
		t.Fatalf("se esperaban al menos 3 dias para 2099, se obtuvo %d", len(byYear))
	}
	for i := 1; i < len(byYear); i++ {
		if intValue(t, byYear[i-1].ID, "byYear") >= intValue(t, byYear[i].ID, "byYear") {
			t.Fatalf("FindByYear no esta ordenado por id: %v", byYear)
		}
	}
	for _, row := range byYear {
		if intValue(t, row.ID, "byYear") == 900003 {
			t.Fatal("el dia sin anyo no deberia aparecer en FindByYear")
		}
	}

	hasCatches, err := repo.HasCatches(900001)
	mustNoErr(t, err, "HasCatches existente")
	if !hasCatches {
		t.Fatal("se esperaban capturas para el dia 900001")
	}

	hasCatches, err = repo.HasCatches(900002)
	mustNoErr(t, err, "HasCatches sin capturas")
	if hasCatches {
		t.Fatal("no se esperaban capturas para el dia 900002")
	}

	expectDBError(t, tx, errs.ErrIntegrity, "DeleteByID con capturas", func() error {
		return repo.DeleteByID(900001)
	})
	mustNoErr(t, repo.DeleteByID(900002), "DeleteByID existente")
	mustErrIs(t, repo.DeleteByID(999999), errs.ErrNotFound, "DeleteByID inexistente")
}

func TestFishingAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.Fishing

	id, err := repo.Save(model.FishingModel{
		FishID: intPtr(900001), Notes: strPtr("IT-pesca"), Caught: boolPtr(true),
		Weight: floatPtr(2.5), Latitude: floatPtr(43.1), Longitude: floatPtr(-8.1),
		LatitudeImg: floatPtr(43.1), LongitudeImg: floatPtr(-8.1),
		GeographicalLocationID: intPtr(900001), IDDiveDay: intPtr(900001),
		SightingTime: strPtr("11:00"),
	})
	mustNoErr(t, err, "Save")

	got, err := repo.GetByID(id)
	mustNoErr(t, err, "GetByID")
	if got.Name == nil || *got.Name != "IT-Pez-9" {
		t.Fatalf("nombre inesperado: %v", got.Name)
	}
	if got.Site == nil || *got.Site != "IT-RIA-9" {
		t.Fatalf("sitio inesperado: %v", got.Site)
	}
	if got.FirstLifeWarning == nil || *got.FirstLifeWarning != "ENE" {
		t.Fatalf("firstLifeWarning deberia venir de fish.firstSighting: %v", got.FirstLifeWarning)
	}
	if intValue(t, got.GeographieID, "fishing.GeographieID") != 900001 {
		t.Fatal("id geografico inesperado")
	}
	if intValue(t, got.DiveDayID, "fishing.DiveDayID") != 900001 {
		t.Fatal("id de dive day inesperado")
	}

	_, err = repo.GetByID(999999)
	mustErrIs(t, err, errs.ErrNotFound, "GetByID inexistente")

	got.Notes = strPtr("IT-pesca-editada")
	updatedID, err := repo.Update(got)
	mustNoErr(t, err, "Update")
	if updatedID != id {
		t.Fatalf("id actualizado inesperado: %d", updatedID)
	}
	edited, err := repo.GetByID(id)
	mustNoErr(t, err, "GetByID tras Update")
	if strValue(t, edited.Notes, "notes") != "IT-pesca-editada" {
		t.Fatal("las notas no se actualizaron")
	}

	_, err = repo.Update(model.FishingDetailsModel{})
	mustErrIs(t, err, errs.ErrNotFound, "Update sin id")

	_, err = repo.Update(model.FishingDetailsModel{ID: intPtr(999999)})
	mustErrIs(t, err, errs.ErrNotFound, "Update inexistente")

	expectDBError(t, tx, errs.ErrIntegrity, "Save sin pez", func() error {
		_, err := repo.Save(model.FishingModel{
			Notes: strPtr("IT-sin-pez"), Caught: boolPtr(false),
			Latitude: floatPtr(43.1), Longitude: floatPtr(-8.1),
			LatitudeImg: floatPtr(43.1), LongitudeImg: floatPtr(-8.1),
			GeographicalLocationID: intPtr(900001), IDDiveDay: intPtr(900001),
		})
		return err
	})

	mustNoErr(t, repo.DeleteByID(id), "DeleteByID existente")
	mustNoErr(t, repo.DeleteByID(id), "DeleteByID repetido")
	mustNoErr(t, repo.DeleteByID(999999), "DeleteByID inexistente")
}

func TestFishingDayCatchAdapter(t *testing.T) {
	adapters, tx := newTestAdapters(t)
	repo := adapters.FishingDayCatches

	id, err := repo.Save(model.FishingDayCatchModel{
		FishID: intPtr(900001), IDFishingDay: intPtr(900001), GeographicalLocationID: intPtr(900001),
		Latitude: floatPtr(43.1), Longitude: floatPtr(-8.1), Weight: floatPtr(1.5),
		SightingTime: strPtr("10:45"), Caught: boolPtr(true), Notes: strPtr("IT-captura"),
		LatitudeImg: floatPtr(43.1), LongitudeImg: floatPtr(-8.1), IDBait: intPtr(900001),
	})
	mustNoErr(t, err, "Save")

	got, err := repo.FindByID(id)
	mustNoErr(t, err, "FindByID")
	if got.IDFishingDay != nil {
		t.Fatal("el mapper deja idFishingDay a nil")
	}
	if intValue(t, got.IDBait, "catch.IDBait") != 900001 {
		t.Fatal("idBait inesperado")
	}
	if strValue(t, got.BaitName, "catch.BaitName") != "IT-Cebo-9" {
		t.Fatal("baitName inesperado")
	}
	if strValue(t, got.Name, "catch.Name") != "IT-Pez-9" {
		t.Fatal("nombre inesperado")
	}
	if strValue(t, got.Site, "catch.Site") != "IT-RIA-9" {
		t.Fatal("sitio inesperado")
	}
	if intValue(t, got.GeographicalLocationID, "catch.GeographicalLocationID") != 900001 {
		t.Fatal("id geografico inesperado")
	}

	missing, err := repo.FindByID(999999)
	mustNoErr(t, err, "FindByID inexistente")
	if missing.ID != nil {
		t.Fatalf("se esperaba un modelo cero, se obtuvo %+v", missing)
	}

	withNullDay := got
	withNullDay.ID = intPtr(900001)
	withNullDay.IDFishingDay = nil
	expectDBError(t, tx, errs.ErrIntegrity, "Update sin idFishingDay", func() error {
		_, err := repo.Update(withNullDay)
		return err
	})

	got.IDFishingDay = intPtr(900001)
	got.Notes = strPtr("IT-captura-editada")
	got.Caught = boolPtr(false)
	updatedID, err := repo.Update(got)
	mustNoErr(t, err, "Update")
	if updatedID != id {
		t.Fatalf("id actualizado inesperado: %d", updatedID)
	}
	edited, err := repo.FindByID(id)
	mustNoErr(t, err, "FindByID tras Update")
	if strValue(t, edited.Notes, "notes") != "IT-captura-editada" {
		t.Fatal("las notas no se actualizaron")
	}
	if edited.Caught == nil || *edited.Caught {
		t.Fatal("caught no se actualizo")
	}

	_, err = repo.Update(model.FishingDayCatchModel{})
	mustErrIs(t, err, errs.ErrNotFound, "Update sin id")

	mustNoErr(t, repo.DeleteByID(900002), "DeleteByID existente")
	deleted, err := repo.FindByID(900002)
	mustNoErr(t, err, "FindByID tras borrado")
	if deleted.ID != nil {
		t.Fatalf("se esperaba un modelo cero tras borrar, se obtuvo %+v", deleted)
	}

	mustNoErr(t, repo.DeleteByID(999999), "DeleteByID inexistente")
}
