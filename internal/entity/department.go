package entity

import "gopkg.in/guregu/null.v4"

type Department struct {
	Id             uint64   `db:"id"`
	BusinessUnitId null.Int `db:"business_unit_id"`
	Name           string   `db:"name"`
	Status         null.Int `db:"status"`
	Default
}
