package model

type Request_UserLogin struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type Request_UserCreate struct {
	Name         string `json:"name" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password" validate:"required"`
	Status       int    `json:"status"`
	DepartmentId int64  `json:"departmentId" validate:"required,gt=0"`
	RoleId       int64  `json:"roleId" validate:"required,gt=0"`
}

type Query_UserList struct {
	Search string `query:"search"`
	DefaultPaginationQuery
}

type Response_UserListItem struct {
	Id         uint64 `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Role       string `json:"role"`
	Email      string `json:"email"`
	Status     int    `json:"status"`
}

type Response_UserDetail struct {
	ID           uint64  `json:"id"`
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Status       int     `json:"status"`
	RoleId       *int64  `json:"roleId"`
	Role         string  `json:"role"`
	DepartmentId string  `json:"departmentId"`
	Department   string  `json:"department"`
	Default
}

type Request_UserUpdate struct {
	Name         string `json:"name" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password"`
	Status       int    `json:"status"`
	DepartmentId int64  `json:"departmentId" validate:"required,gt=0"`
	RoleId       int64  `json:"roleId" validate:"required,gt=0"`
}

type Response_UserLoginData struct {
	Id         uint64 `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Department string `json:"department"`
	Email      string `json:"email"`
	Status     int    `json:"status"`
}
