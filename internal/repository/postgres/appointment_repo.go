package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type AppointmentRepo struct {
	db DBTX
}

func NewAppointmentRepo(db DBTX) *AppointmentRepo {
	return &AppointmentRepo{db: db}
}

const appointmentColumns = `id, client_id, specialist_id, procedure_id, start_at, end_at, status,
	COALESCE(comment, ''), created_at, updated_at`

func scanAppointment(row interface{ Scan(...any) error }) (*domain.Appointment, error) {
	var a domain.Appointment
	err := row.Scan(&a.ID, &a.ClientID, &a.SpecialistID, &a.ProcedureID, &a.StartAt, &a.EndAt,
		&a.Status, &a.Comment, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

const overlapQuery = `SELECT EXISTS (
	SELECT 1 FROM appointments
	WHERE specialist_id = $1
	  AND status <> 'cancelled'
	  AND start_at < $3
	  AND end_at > $2)`

// Create блокирует строку специалиста, чтобы две параллельные записи на одно время
// не прошли проверку пересечения одновременно.
func (r *AppointmentRepo) Create(ctx context.Context, a *domain.Appointment) error {
	if err := checkID(a.ClientID, a.SpecialistID, a.ProcedureID); err != nil {
		return err
	}

	return WithTx(ctx, r.db, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `SELECT id FROM specialists WHERE id = $1 FOR UPDATE`, a.SpecialistID).Scan(&id)
		if err != nil {
			return mapError(err)
		}

		var busy bool
		if err := tx.QueryRow(ctx, overlapQuery, a.SpecialistID, a.StartAt, a.EndAt).Scan(&busy); err != nil {
			return mapError(err)
		}
		if busy {
			return domain.ErrConflict
		}

		const q = `INSERT INTO appointments (client_id, specialist_id, procedure_id, start_at, end_at, comment)
		           VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		           RETURNING id, status, created_at, updated_at`
		err = tx.QueryRow(ctx, q, a.ClientID, a.SpecialistID, a.ProcedureID, a.StartAt, a.EndAt, a.Comment).
			Scan(&a.ID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
		return mapError(err)
	})
}

func (r *AppointmentRepo) GetByID(ctx context.Context, id string) (*domain.Appointment, error) {
	if err := checkID(id); err != nil {
		return nil, err
	}
	q := `SELECT ` + appointmentColumns + ` FROM appointments WHERE id = $1`
	a, err := scanAppointment(r.db.QueryRow(ctx, q, id))
	if err != nil {
		return nil, mapError(err)
	}
	return a, nil
}

func (r *AppointmentRepo) ListBySpecialist(ctx context.Context, specialistID string, from, to time.Time, limit, offset int) ([]domain.Appointment, error) {
	if err := checkID(specialistID); err != nil {
		return nil, err
	}
	limit, offset = normalizePage(limit, offset)
	q := `SELECT ` + appointmentColumns + `
	      FROM appointments
	      WHERE specialist_id = $1 AND start_at >= $2 AND start_at < $3
	      ORDER BY start_at, id
	      LIMIT $4 OFFSET $5`

	rows, err := r.db.Query(ctx, q, specialistID, from, to, limit, offset)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	list := make([]domain.Appointment, 0, limit)
	for rows.Next() {
		a, err := scanAppointment(rows)
		if err != nil {
			return nil, mapError(err)
		}
		list = append(list, *a)
	}
	return list, mapError(rows.Err())
}

func (r *AppointmentRepo) HasOverlap(ctx context.Context, specialistID string, start, end time.Time) (bool, error) {
	if err := checkID(specialistID); err != nil {
		return false, err
	}
	var busy bool
	err := r.db.QueryRow(ctx, overlapQuery, specialistID, start, end).Scan(&busy)
	return busy, mapError(err)
}

func (r *AppointmentRepo) UpdateStatus(ctx context.Context, id string, status domain.AppointmentStatus) error {
	if err := checkID(id); err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, `UPDATE appointments SET status = $1, updated_at = now() WHERE id = $2`, status, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AppointmentRepo) Delete(ctx context.Context, id string) error {
	if err := checkID(id); err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, `DELETE FROM appointments WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
