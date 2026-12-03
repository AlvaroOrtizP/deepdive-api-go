// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/model"
)

// BaitAdapter implementa el puerto driven.Bait.
type BaitAdapter struct {
	db Querier
}

var _ interface {
	GetAllBaits() ([]model.BaitModel, error)
	ExistsByID(id int) (bool, error)
} = (*BaitAdapter)(nil)

func NewBait(db Querier) *BaitAdapter { return &BaitAdapter{db: db} }

func (a *BaitAdapter) GetAllBaits() ([]model.BaitModel, error) {
	rows, err := a.db.Query(ctx(), `SELECT id, name FROM bait ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	var out []model.BaitModel
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, mapError(err)
		}
		out = append(out, model.BaitModel{ID: intPtr(id), Name: strPtr(name)})
	}
	return out, mapError(rows.Err())
}

func (a *BaitAdapter) ExistsByID(id int) (bool, error) {
	var exists bool
	err := a.db.QueryRow(ctx(), `SELECT EXISTS (SELECT 1 FROM bait WHERE id = $1)`, id).Scan(&exists)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return exists, mapError(err)
}
