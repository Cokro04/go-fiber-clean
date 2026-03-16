package entity

import "gopkg.in/guregu/null.v4"

type RolePrivilege struct {
	RoleId      uint64 `db:"role_id"`
	PrivilegeId uint64 `db:"privilege_id"`
	Status      int    `db:"status"`
}

type View_RolePrivilege struct {
	RolePrivilege
	Feature  string   `db:"feature"`
	ParentId null.Int `db:"parent_id"`
}
