package entity

import "gopkg.in/guregu/null.v4"

type Privilege struct {
	Id       uint64   `db:"id"`
	Name     string   `db:"name"`
	Feature  string   `db:"feature"`
	Status   int      `db:"status"`
	ParentId null.Int `db:"parent_id"`
	Default
}
