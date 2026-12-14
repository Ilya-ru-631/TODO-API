package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"todo_api/internal/models"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func nullStringToPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	return &ns.String
}

func (p *PostgresRepo) ExistsAliveTitle(ctx context.Context, userID int, title string) (bool, error) {
	query := `SELECT EXISTS
	(SELECT 1 FROM tasks 
	WHERE user_id = $1 
	AND title = $2
	AND done = false)`

	row := p.db.QueryRowContext(ctx, query, userID, title)

	var flag bool
	err := row.Scan(&flag)
	if err != nil {
		return false, err
	}
	return flag, nil
}

func (p *PostgresRepo) GetAll(ctx context.Context, userID int, pag models.Pagination) ([]models.Task, int, error) {
	offset, err := pag.Offset()
	if err != nil {
		return nil, 0, err
	}

	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query := `SELECT id, title, description, done, user_id 
	FROM tasks 
	WHERE user_id = $1
	ORDER BY id
	LIMIT $2 OFFSET $3`

	rows, err := p.db.QueryContext(ctx, query, userID, pag.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = rows.Close()
	}()

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var t models.Task
		var desc sql.NullString

		if err := rows.Scan(&t.ID, &t.Title, &desc, &t.Done, &t.UserID); err != nil {
			return nil, 0, err
		}

		t.Description = nullStringToPtr(desc)
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	queryTotal := `SELECT COUNT(*) FROM tasks WHERE user_id = $1`

	row := p.db.QueryRowContext(ctx, queryTotal, userID)
	var total int
	if err = row.Scan(&total); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

func (p *PostgresRepo) GetByID(ctx context.Context, id, userID int) (models.Task, error) {
	query := "SELECT id, title, description, done, user_id FROM tasks WHERE id = $1 AND user_id = $2"

	row := p.db.QueryRowContext(ctx, query, id, userID)
	var t models.Task
	var desc sql.NullString

	err := row.Scan(&t.ID, &t.Title, &desc, &t.Done, &t.UserID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Task{}, ErrTaskNotFound
		}
		return models.Task{}, err
	}

	t.Description = nullStringToPtr(desc)
	return t, nil
}

func (p *PostgresRepo) Create(ctx context.Context, t models.Task) (models.Task, error) {
	if t.Title == "" {
		return models.Task{}, fmt.Errorf("text should not be empty: %w", ErrValidation)
	}

	query := "INSERT INTO tasks (title, description, done, user_id) VALUES ($1, $2, $3, $4) RETURNING id"

	row := p.db.QueryRowContext(ctx, query, t.Title, t.Description, t.Done, t.UserID)

	if err := row.Scan(&t.ID); err != nil {
		return models.Task{}, err
	}

	return t, nil
}

func (p *PostgresRepo) Update(ctx context.Context, id, userID int, t models.Task) (models.Task, error) {
	if t.Title == "" {
		return models.Task{}, fmt.Errorf("text should not be empty: %w", ErrValidation)
	}

	query := "UPDATE tasks SET title = $1, description = $2, done = $3 WHERE id = $4 AND user_id = $5"

	result, err := p.db.ExecContext(ctx, query, t.Title, t.Description, t.Done, id, userID)

	if err != nil {
		return models.Task{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.Task{}, err
	}

	if rowsAffected == 0 {
		return models.Task{}, ErrTaskNotFound
	}

	t.ID = id
	t.UserID = userID
	return t, nil
}

func (p *PostgresRepo) Delete(ctx context.Context, id, userID int) error {
	query := "DELETE FROM tasks WHERE id = $1 AND user_id = $2"

	result, err := p.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil

}
