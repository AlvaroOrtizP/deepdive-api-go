// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier abstrae el pool y una transaccion de pgx. Ambos exponen los mismos
// metodos, de modo que los adaptadores pueden ejecutarse dentro de una
// transaccion sin cambiar los puertos driven.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

var (
	_ Querier = (*pgxpool.Pool)(nil)
	_ Querier = (pgx.Tx)(nil)
)

// Adapters agrupa los adaptadores PostgreSQL. Cada uno implementa su puerto
// driven correspondiente; Auth implementa el puerto de autenticacion.
type Adapters struct {
	Auth                 *AuthAdapter
	Baits                *BaitAdapter
	Configurations       *ConfigurationAdapter
	DiveDays             *DiveDayAdapter
	Fish                 *FishAdapter
	Fishing              *FishingAdapter
	FishingDayCatches    *FishingDayCatchAdapter
	FishingDays          *FishingDayAdapter
	Sightings            *FishSightingAdapter
	GeographicalLocation *GeographicalLocationAdapter
	TideTables           *TideTableAdapter
	WindConditions       *WindConditionsAdapter
}

// NewAdapters construye todos los adaptadores sobre el Querier indicado. Si el
// Querier es una transaccion, todas las operaciones participan en ella.
func NewAdapters(q Querier) *Adapters {
	return &Adapters{
		Auth:                 NewAuth(q),
		Baits:                NewBait(q),
		Configurations:       NewConfiguration(q),
		DiveDays:             NewDiveDay(q),
		Fish:                 NewFish(q),
		Fishing:              NewFishing(q),
		FishingDayCatches:    NewFishingDayCatch(q),
		FishingDays:          NewFishingDay(q),
		Sightings:            NewFishSighting(q),
		GeographicalLocation: NewGeographicalLocation(q),
		TideTables:           NewTideTable(q),
		WindConditions:       NewWindConditions(q),
	}
}

// NewAdaptersFromPool construye los adaptadores sobre un pool de conexiones.
func NewAdaptersFromPool(pool *pgxpool.Pool) *Adapters {
	return NewAdapters(pool)
}

// WithTx ejecuta fn dentro de una transaccion y la confirma si fn termina sin
// error. Si fn falla o entra en panico, la transaccion se revierte.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(Querier) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return mapError(err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(context.Background())
		}
	}()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return mapError(err)
	}
	committed = true
	return nil
}
