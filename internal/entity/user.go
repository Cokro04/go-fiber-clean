package entity

import "gopkg.in/guregu/null.v4"

type User struct {
	Id           uint64   `db:"id"`
	Name         string   `db:"name"`
	Email        string   `db:"email"`
	Password     string   `db:"password"`
	Status       int      `db:"status"`
	DepartmentId null.Int `db:"department_id"`
	RoleId       null.Int `db:"role_id"`
	Default
}

type View_User struct {
	User
	DepartmentName null.String `db:"department_name"`
	RoleName       null.String `db:"role_name"`
}

type View_UserList struct {
	Id         uint64      `db:"id"`
	Name       string      `db:"name"`
	Email      null.String `db:"email"`
	Department null.String `db:"department"`
	Role       null.String `db:"role"`
	Status     int         `db:"status"`
}
