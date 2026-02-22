package client

import (
	"context"
	"errors"
	"fmt"
	"simple_project/internal/util"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresClientRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresClientRepository(pool *pgxpool.Pool) ClientRepository {
	return &postgresClientRepository{pool: pool}
}

func (r *postgresClientRepository) GetExecutor(ctx context.Context) util.QueryExecutor {
	if tx, ok := util.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *postgresClientRepository) ClientExists(ctx context.Context, id int) (bool, error) {
	exec := r.GetExecutor(ctx)

	query := `SELECT EXISTS (SELECT 1 FROM clients WHERE id = $1)`
	var exists bool

	err := exec.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check client existence: %w", err)
	}
	return exists, nil
}

func (r *postgresClientRepository) Create(ctx context.Context, client *Client) error {
	exec := r.GetExecutor(ctx)

	query := `INSERT INTO clients (surname, name, middle_name) VALUES ($1, $2, $3) RETURNING id`
	err := exec.QueryRow(ctx, query, client.Surname, client.Name, client.MiddleName).Scan(&client.Id)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	return nil
}

func (r *postgresClientRepository) GetByID(ctx context.Context, id int) (*Client, error) {
	exec := r.GetExecutor(ctx)

	query := `SELECT id, surname, name, middle_name FROM clients WHERE id = $1`
	var client Client
	err := exec.QueryRow(ctx, query, id).Scan(&client.Id, &client.Surname, &client.Name, &client.MiddleName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to get client by id: %w", err)
	}
	return &client, nil
}

func (r *postgresClientRepository) Update(ctx context.Context, client *Client) error {
	exec := r.GetExecutor(ctx)

	query := `UPDATE clients SET surname = $1, name = $2, middle_name = $3 WHERE id = $4`
	cmdTag, err := exec.Exec(ctx, query, client.Surname, client.Name, client.MiddleName, client.Id)
	if err != nil {
		return fmt.Errorf("failed to update client: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresClientRepository) Delete(ctx context.Context, id int) error {
	exec := r.GetExecutor(ctx)

	query := `DELETE FROM clients WHERE id = $1`
	cmdTag, err := exec.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete client: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *postgresClientRepository) List(ctx context.Context) ([]*Client, error) {
	exec := r.GetExecutor(ctx)

	query := `SELECT id, surname, name, middle_name FROM clients`
	rows, err := exec.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list clients: %w", err)
	}
	defer rows.Close()

	var clients []*Client
	for rows.Next() {
		var client Client
		if err := rows.Scan(&client.Id, &client.Surname, &client.Name, &client.MiddleName); err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}
		clients = append(clients, &client)
	}
	return clients, nil
}
