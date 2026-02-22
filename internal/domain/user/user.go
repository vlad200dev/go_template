package user

import "time"

type User struct {
	Id       int       `db:"id,primarykey"`
	Username string    `db:"username"`
	Email    string    `db:"email"`
	Password string    `db:"password"`
	CreateAt time.Time `db:"created_at"`
}
