package client

import "time"

type Client struct {
	Id         int       `db:"id,primarykey"`
	Name       string    `db:"name"`
	Surname    string    `db:"surname"`
	MiddleName string    `db:"middle_name"`
	CreatedAt  time.Time `db:"created_at"`
}
