package profile

import (
	"context"
	"errors"
	"fmt"
	"simple_project/internal/domain/user"
	"simple_project/internal/util"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresProfileRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresProfileRepository(pool *pgxpool.Pool) ProfileRepository {
	return &postgresProfileRepository{pool: pool}
}

func (r *postgresProfileRepository) GetExecutor(ctx context.Context) util.QueryExecutor {
	if tx, ok := util.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *postgresProfileRepository) Create(ctx context.Context, profile *Profile) error {
	exec := r.GetExecutor(ctx)

	query := `INSERT INTO profiles (user_id, logo, created_at) VALUES ($1, $2, $3) RETURNING id`

	err := exec.QueryRow(ctx, query, profile.UserId, profile.Logo, time.Now()).Scan(&profile.ID)
	if err != nil {
		return fmt.Errorf("failed to create profile: %w", err)
	}
	return nil
}

func (r *postgresProfileRepository) GetByID(ctx context.Context, id int) (*ProfileWithUser, error) {
	exec := r.GetExecutor(ctx)

	query := `
				SELECT 
					p.id,
					p.user_id,
					p.logo,
					p.created_at,
					u.id,
					u.username,
					u.email,
					u.created_at
				FROM profiles p
				JOIN users u ON u.id = p.user_id
				WHERE p.id = $1
`

	var profile Profile
	var usr user.User

	err := exec.QueryRow(ctx, query, id).Scan(
		&profile.ID,
		&profile.UserId,
		&profile.Logo,
		&profile.createAt,
		&usr.Id,
		&usr.Username,
		&usr.Email,
		&usr.CreateAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("profile not found")
		}
		return nil, fmt.Errorf("failed to get profile by id: %w", err)
	}

	return &ProfileWithUser{
		Profile: &profile,
		User:    &usr,
	}, nil
}

func (r *postgresProfileRepository) Update(ctx context.Context, profile *Profile) error {
	exec := r.GetExecutor(ctx)

	query := `UPDATE profiles SET user_id = $1, logo = $2 WHERE id = $3`

	cmdTag, err := exec.Exec(ctx, query, profile.UserId, profile.Logo, profile.ID)
	if err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresProfileRepository) Delete(ctx context.Context, id int) error {
	exec := r.GetExecutor(ctx)

	query := `DELETE FROM profiles WHERE id = $1`

	cmdTag, err := exec.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete profile: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresProfileRepository) List(ctx context.Context) ([]*ProfileWithUser, error) {
	exec := r.GetExecutor(ctx)

	query := `
				SELECT 
					p.id,
					p.user_id,
					p.logo,
					p.created_at,
					u.id,
					u.username,
					u.email,
					u.password,
					u.created_at
				FROM profiles p
				JOIN users u ON u.id = p.user_id
			`

	rows, err := exec.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list profiles: %w", err)
	}
	defer rows.Close()

	var result []*ProfileWithUser
	for rows.Next() {
		var profile Profile
		var usr user.User

		err := rows.Scan(
			&profile.ID,
			&profile.UserId,
			&profile.Logo,
			&profile.createAt,
			&usr.Id,
			&usr.Username,
			&usr.Email,
			&usr.Password,
			&usr.CreateAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan profile with user: %w", err)
		}

		result = append(result, &ProfileWithUser{
			Profile: &profile,
			User:    &usr,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return result, nil
}
