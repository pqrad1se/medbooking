package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/pqrad1se/medbooking/internal/domain"
)

type SpecialistRepo struct {
	db DBTX
}

func NewSpecialistRepo(db DBTX) *SpecialistRepo {
	return &SpecialistRepo{db: db}
}

const specialistSelect = `SELECT s.id, s.user_id, u.full_name, s.specialization, COALESCE(s.bio, ''), s.is_active, s.created_at
	FROM specialists s JOIN users u ON u.id = s.user_id`

func scanSpecialist(row interface{ Scan(...any) error }) (*domain.Specialist, error) {
	var s domain.Specialist
	err := row.Scan(&s.ID, &s.UserID, &s.FullName, &s.Specialization, &s.Bio, &s.IsActive, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SpecialistRepo) Create(ctx context.Context, s *domain.Specialist) error {
	if err := checkID(s.UserID); err != nil {
		return err
	}
	const q = `INSERT INTO specialists (user_id, specialization, bio, is_active)
	           VALUES ($1, $2, NULLIF($3, ''), $4)
	           RETURNING id, created_at`
	err := r.db.QueryRow(ctx, q, s.UserID, s.Specialization, s.Bio, s.IsActive).
		Scan(&s.ID, &s.CreatedAt)
	return mapError(err)
}

func (r *SpecialistRepo) GetByID(ctx context.Context, id string) (*domain.Specialist, error) {
	if err := checkID(id); err != nil {
		return nil, err
	}
	s, err := scanSpecialist(r.db.QueryRow(ctx, specialistSelect+` WHERE s.id = $1`, id))
	if err != nil {
		return nil, mapError(err)
	}
	return s, nil
}

func (r *SpecialistRepo) List(ctx context.Context, limit, offset int) ([]domain.Specialist, error) {
	limit, offset = normalizePage(limit, offset)
	rows, err := r.db.Query(ctx, specialistSelect+` ORDER BY u.full_name, s.id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	list := make([]domain.Specialist, 0, limit)
	for rows.Next() {
		s, err := scanSpecialist(rows)
		if err != nil {
			return nil, mapError(err)
		}
		list = append(list, *s)
	}
	return list, mapError(rows.Err())
}

func (r *SpecialistRepo) Delete(ctx context.Context, id string) error {
	if err := checkID(id); err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, `DELETE FROM specialists WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SpecialistRepo) AddProcedure(ctx context.Context, specialistID, procedureID string) error {
	if err := checkID(specialistID, procedureID); err != nil {
		return err
	}
	const q = `INSERT INTO specialist_procedures (specialist_id, procedure_id)
	           VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(ctx, q, specialistID, procedureID)
	return mapError(err)
}

func (r *SpecialistRepo) HasProcedure(ctx context.Context, specialistID, procedureID string) (bool, error) {
	if err := checkID(specialistID, procedureID); err != nil {
		return false, err
	}
	const q = `SELECT EXISTS (
	               SELECT 1 FROM specialist_procedures
	               WHERE specialist_id = $1 AND procedure_id = $2)`
	var ok bool
	err := r.db.QueryRow(ctx, q, specialistID, procedureID).Scan(&ok)
	return ok, mapError(err)
}

type ScheduleRepo struct {
	db DBTX
}

func NewScheduleRepo(db DBTX) *ScheduleRepo {
	return &ScheduleRepo{db: db}
}

func (r *ScheduleRepo) Set(ctx context.Context, s *domain.WorkSchedule) error {
	if err := checkID(s.SpecialistID); err != nil {
		return err
	}
	const q = `INSERT INTO work_schedules (specialist_id, weekday, start_time, end_time)
	           VALUES ($1, $2, $3, $4)
	           ON CONFLICT (specialist_id, weekday)
	           DO UPDATE SET start_time = EXCLUDED.start_time, end_time = EXCLUDED.end_time
	           RETURNING id`
	err := r.db.QueryRow(ctx, q, s.SpecialistID, s.Weekday, toPgTime(s.Start), toPgTime(s.End)).Scan(&s.ID)
	return mapError(err)
}

func (r *ScheduleRepo) GetByWeekday(ctx context.Context, specialistID string, weekday int) (*domain.WorkSchedule, error) {
	if err := checkID(specialistID); err != nil {
		return nil, err
	}
	const q = `SELECT id, specialist_id, weekday, start_time, end_time
	           FROM work_schedules WHERE specialist_id = $1 AND weekday = $2`
	var (
		s          domain.WorkSchedule
		start, end pgtype.Time
	)
	err := r.db.QueryRow(ctx, q, specialistID, weekday).Scan(&s.ID, &s.SpecialistID, &s.Weekday, &start, &end)
	if err != nil {
		return nil, mapError(err)
	}
	s.Start = fromPgTime(start)
	s.End = fromPgTime(end)
	return &s, nil
}
