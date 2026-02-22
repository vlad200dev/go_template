package profile

import (
	"simple_project/internal/domain/user"
	"time"
)

type Profile struct {
	ID       int       `db:"id,primarykey"`
	UserId   int       `db:"user_id"`
	createAt time.Time `db:"created_at"`
	Logo     string    `db:"logo"`
}

type ProfileWithUser struct {
	Profile *Profile
	User    *user.User
}
