package client

import "context"

type ClientRepository interface {
	Create(ctx context.Context, client *Client) error
	GetByID(ctx context.Context, id int) (*Client, error)
	Update(ctx context.Context, client *Client) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context) ([]*Client, error)
	ClientExists(ctx context.Context, id int) (bool, error)
}
