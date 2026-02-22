package profile

import "context"

type ProfileRepository interface {
	Create(ctx context.Context, profile *Profile) error
	GetByID(ctx context.Context, id int) (*ProfileWithUser, error)
	Update(ctx context.Context, profile *Profile) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context) ([]*ProfileWithUser, error)
}
