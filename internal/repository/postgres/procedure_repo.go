package postgres

import (
	"context"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type ProcedureRepo struct {
	db DBTX
}

func NewProcedureRepo(db DBTX) *ProcedureRepo {
	return &ProcedureRepo{db: db}
}

const procedureColumns = `id, name, COALESCE(description, ''), duration_min, price, created_at`

func scanProcedure(row interface{ Scan(...any) error }) (*domain.Procedure, error) {
	var p domain.Procedure
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.DurationMin, &p.Price, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProcedureRepo) Create(ctx context.Context, p *domain.Procedure) error {
	const q = `INSERT INTO procedures (name, description, duration_min, price)
	           VALUES ($1, NULLIF($2, ''), $3, $4)
	           RETURNING id, created_at`
	err := r.db.QueryRow(ctx, q, p.Name, p.Description, p.DurationMin, p.Price).
		Scan(&p.ID, &p.CreatedAt)
	return mapError(err)
}

func (r *ProcedureRepo) GetByID(ctx context.Context, id string) (*domain.Procedure, error) {
	if err := checkID(id); err != nil {
		return nil, err
	}
	q := `SELECT ` + procedureColumns + ` FROM procedures WHERE id = $1`
	p, err := scanProcedure(r.db.QueryRow(ctx, q, id))
	if err != nil {
		return nil, mapError(err)
	}
	return p, nil
}

func (r *ProcedureRepo) List(ctx context.Context, limit, offset int) ([]domain.Procedure, error) {
	limit, offset = normalizePage(limit, offset)
	q := `SELECT ` + procedureColumns + ` FROM procedures ORDER BY name, id LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	list := make([]domain.Procedure, 0, limit)
	for rows.Next() {
		p, err := scanProcedure(rows)
		if err != nil {
			return nil, mapError(err)
		}
		list = append(list, *p)
	}
	return list, mapError(rows.Err())
}

func (r *ProcedureRepo) Update(ctx context.Context, p *domain.Procedure) error {
	if err := checkID(p.ID); err != nil {
		return err
	}
	const q = `UPDATE procedures
	           SET name = $1, description = NULLIF($2, ''), duration_min = $3, price = $4
	           WHERE id = $5`
	tag, err := r.db.Exec(ctx, q, p.Name, p.Description, p.DurationMin, p.Price, p.ID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProcedureRepo) Delete(ctx context.Context, id string) error {
	if err := checkID(id); err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, `DELETE FROM procedures WHERE id = $1`, id)
	if err != nil {
		// 23503 → ErrConflict: по процедуре уже есть записи
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
