package repository

import (
	"context"

	"go-fiber-clean/internal/entity"
	"go-fiber-clean/internal/model"
	"go-fiber-clean/pkg/transactor"

	"go.uber.org/zap"
)

// =====================
// INTERFACE
// =====================

type RoleRepository interface {
	Insert(ctx context.Context, param entity.Role) (uint64, error)
	UpdateOne(ctx context.Context, id uint64, param entity.Role) error
	FindByID(ctx context.Context, id uint64) (*entity.Role, error)
	FindByName(ctx context.Context, name string) (*entity.Role, error)
	DeleteByID(ctx context.Context, id, userId uint64) error
	List(ctx context.Context, filter model.Query_RoleList) ([]entity.Role, model.PaginationMeta, error)
	MassDeleteRolePrivilegeByRoleId(ctx context.Context, roleIDs uint64) error
	MassInsertRolePrivileges(ctx context.Context, rolePrivileges []entity.RolePrivilege) error
	InsertRolePrivilege(ctx context.Context, rolePrivilege entity.RolePrivilege) error
	UpdateRolePrivilege(ctx context.Context, roleId, privilegeId uint64, status int) error
	DeleteRolePrivilege(ctx context.Context, roleId, privilegeId uint64) error
	ListPrivilege(ctx context.Context) ([]entity.Privilege, error)
	ListRolePrivilegeByRoleId(ctx context.Context, roleID uint64) ([]entity.View_RolePrivilege, error)
}

// =====================
// IMPLEMENTATION
// =====================

type roleRepositoryImpl struct {
	log      *zap.Logger
	dbGetter transactor.DBGetter
}

func NewRoleRepository(log *zap.Logger, dbGetter transactor.DBGetter) RoleRepository {
	return &roleRepositoryImpl{log: log, dbGetter: dbGetter}
}

func NewRoleRepositoryStub() RoleRepository {
	return &roleRepositoryImpl{}
}

func (r *roleRepositoryImpl) Insert(ctx context.Context, param entity.Role) (uint64, error) {
	return 0, nil
}

func (r *roleRepositoryImpl) UpdateOne(ctx context.Context, id uint64, param entity.Role) error {
	return nil
}

func (r *roleRepositoryImpl) FindByID(ctx context.Context, id uint64) (*entity.Role, error) {
	return nil, nil
}

func (r *roleRepositoryImpl) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	return nil, nil
}

func (r *roleRepositoryImpl) DeleteByID(ctx context.Context, id, userId uint64) error {
	return nil
}

func (r *roleRepositoryImpl) List(ctx context.Context, filter model.Query_RoleList) ([]entity.Role, model.PaginationMeta, error) {
	return nil, model.PaginationMeta{}, nil
}

func (r *roleRepositoryImpl) MassDeleteRolePrivilegeByRoleId(ctx context.Context, roleIDs uint64) error {
	return nil
}

func (r *roleRepositoryImpl) MassInsertRolePrivileges(ctx context.Context, rolePrivileges []entity.RolePrivilege) error {
	return nil
}

func (r *roleRepositoryImpl) InsertRolePrivilege(ctx context.Context, rolePrivilege entity.RolePrivilege) error {
	return nil
}

func (r *roleRepositoryImpl) UpdateRolePrivilege(ctx context.Context, roleId, privilegeId uint64, status int) error {
	return nil
}

func (r *roleRepositoryImpl) DeleteRolePrivilege(ctx context.Context, roleId, privilegeId uint64) error {
	return nil
}

func (r *roleRepositoryImpl) ListPrivilege(ctx context.Context) ([]entity.Privilege, error) {
	return nil, nil
}

func (r *roleRepositoryImpl) ListRolePrivilegeByRoleId(ctx context.Context, roleID uint64) ([]entity.View_RolePrivilege, error) {
	return nil, nil
}
