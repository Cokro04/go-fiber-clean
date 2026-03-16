package entity

import "gopkg.in/guregu/null.v4"

type Default struct {
	CreatedAt null.Time `db:"created_at"`
	CreatedBy null.Int  `db:"created_by"`
	UpdatedAt null.Time `db:"updated_at"`
	UpdatedBy null.Int  `db:"updated_by"`
	DeletedAt null.Time `db:"deleted_at"`
	DeletedBy null.Int  `db:"deleted_by"`
}
