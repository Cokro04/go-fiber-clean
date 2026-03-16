package entity

type Role struct {
	Id     uint64 `db:"id"`
	Name   string `db:"name"`
	Status int    `db:"status"`
	Default
}
