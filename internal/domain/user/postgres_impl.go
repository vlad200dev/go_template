package user

import (
	"context"
	"errors"
	"fmt"
	"simple_project/internal/util"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) UserRepository {
	return &postgresUserRepository{pool: pool}
}

func (r *postgresUserRepository) getExecutor(ctx context.Context) util.QueryExecutor {
	if tx, ok := util.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *postgresUserRepository) UserExists(ctx context.Context, id int) (bool, error) {
	exec := r.getExecutor(ctx)

	query := `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`
	var exists bool

	err := exec.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return exists, nil
}

func (r *postgresUserRepository) Create(ctx context.Context, user *User) error {
	exec := r.getExecutor(ctx)

	query := `INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id`
	err := exec.QueryRow(ctx, query, user.Username, user.Email, user.Password).Scan(&user.Id)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *postgresUserRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	exec := r.getExecutor(ctx)

	query := `SELECT id, username, email, password FROM users WHERE username = $1`
	var user User
	err := exec.QueryRow(ctx, query, username).Scan(&user.Id, &user.Username, &user.Email, &user.Password)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id int) (*User, error) {
	exec := r.getExecutor(ctx)

	query := `SELECT id, username, email FROM users WHERE id = $1`
	var user User
	err := exec.QueryRow(ctx, query, id).Scan(&user.Id, &user.Username, &user.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

func (r *postgresUserRepository) Update(ctx context.Context, user *User) error {
	exec := r.getExecutor(ctx)

	query := `UPDATE users SET username = $1, email = $2, password = $3 WHERE id = $4`
	cmdTag, err := exec.Exec(ctx, query, user.Username, user.Email, user.Password, user.Id)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresUserRepository) Delete(ctx context.Context, id int) error {
	exec := r.getExecutor(ctx)

	query := `DELETE FROM users WHERE id = $1`
	cmdTag, err := exec.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresUserRepository) List(ctx context.Context) ([]*User, error) {
	exec := r.getExecutor(ctx)

	query := `SELECT id, username, email, created_at FROM users`
	rows, err := exec.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Id, &user.Username, &user.Email, &user.CreateAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}
	return users, nil
}
