package model

type Query_RoleList struct {
	Search string `query:"search"`
	DefaultPaginationQuery
}

type Request_RoleCreate struct {
	Name       string                       `json:"name" validate:"required"`
	Status     int                          `json:"status"`
	Privileges []Field_RoleDetail_Privilege `json:"privileges" validate:"required"`
}

type Response_RoleList struct {
	ID     uint64 `json:"id"`
	Name   string `json:"name"`
	Status int    `json:"status"`
}

type RoleDetail struct {
	ID         uint64                        `json:"id"`
	Name       string                        `json:"name"`
	Status     int                           `json:"status"`
	Privileges []*Field_RoleDetail_Privilege `json:"privileges"`
	Default
}

type Field_RoleDetail_Privilege struct {
	PrivilegeId   uint64 `json:"privilegeId"`
	PrivilegeName string `json:"privilegeName,omitempty"`
	FeatureName   string `json:"featureName,omitempty"`
	Status        int    `json:"status"`
}
