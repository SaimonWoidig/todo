package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/SaimonWoidig/todo/backend/pkg/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TodoRepository struct {
	db *pgxpool.Pool
}

func NewTodoRepository(db *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{
		db: db,
	}
}

func (r *TodoRepository) GetTodo(ctx context.Context, id uuid.UUID) (*model.Todo, error) {
	query := `
	SELECT id, title, description, is_done, created_at, last_edited_at
	FROM todos
	WHERE id = $1`

	var todo model.Todo
	err := r.db.QueryRow(ctx, query, id).Scan(
		&todo.Id,
		&todo.Title,
		&todo.Description,
		&todo.IsDone,
		&todo.CreatedAt,
		&todo.LastEditedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get todo id %s: %w", id, err)
	}

	return &todo, nil
}

func (r *TodoRepository) DeleteTodo(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM todos WHERE id = $1`

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete todo id %s: %w", id, err)
	}

	return nil
}

func (r *TodoRepository) SaveTodo(ctx context.Context, todo *model.Todo) (*model.Todo, error) {
	if todo == nil {
		return nil, fmt.Errorf("todo cannot be nil")
	}

	query := `
	INSERT INTO todos (id, title, description, is_done, last_edited_at)
	VALUES(
		COALESCE(NULLIF($1::uuid, '00000000-0000-0000-0000-000000000000'::uuid), gen_random_uuid()),
		$2,
		$3,
		$4,
		now()
	)
	ON CONFLICT (id) DO UPDATE SET
		title = EXCLUDED.title,
		description = EXCLUDED.description,
		is_done = EXCLUDED.is_done,
		last_edited_at = now()
	RETURNING id, title, description, is_done, created_at, last_edited_at`

	var created model.Todo

	err := r.db.QueryRow(ctx, query,
		todo.Id,
		todo.Title,
		todo.Description,
		todo.IsDone,
	).Scan(
		&created.Id,
		&created.Title,
		&created.Description,
		&created.IsDone,
		&created.CreatedAt,
		&created.LastEditedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("save todo: %w", err)
	}

	return &created, nil
}

func (r *TodoRepository) GetTodos(ctx context.Context, limit, offset int, isDone *bool) ([]*model.Todo, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if offset < 0 {
		offset = 0
	}

	query := `
	SELECT id, title, description, is_done, created_at, last_edited_at
	FROM todos`

	args := []any{limit, offset}
	if isDone != nil {
		args = append(args, *isDone)
		query += `
		WHERE is_done = $3`
	}
	query += `
		ORDER BY created_at DESC
		LIMIT $1
		OFFSET $2`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query todos: %w", err)
	}
	defer rows.Close()

	todos := []*model.Todo{}

	for rows.Next() {
		var current model.Todo
		err := rows.Scan(
			&current.Id,
			&current.Title,
			&current.Description,
			&current.IsDone,
			&current.CreatedAt,
			&current.LastEditedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan current todo: %w", err)
		}
		todos = append(todos, &current)
	}
	rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate over todos: %w", err)
	}

	return todos, nil
}

func (r *TodoRepository) GetTodoCount(ctx context.Context, isDone *bool) (*int, error) {
	query := `SELECT COUNT(id) FROM todos`
	args := []any{}
	if isDone != nil {
		args = append(args, *isDone)
		query += `
		WHERE is_done = $1`
	}

	var todoCount int

	err := r.db.QueryRow(
		ctx, query, args...).Scan(
		&todoCount,
	)
	if err != nil {
		return nil, fmt.Errorf("count todos: %w", err)
	}

	return &todoCount, nil
}
