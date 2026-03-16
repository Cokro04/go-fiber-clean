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

type UserRepository interface {
	Insert(ctx context.Context, param entity.User) (uint64, error)
	UpdateOne(ctx context.Context, id uint64, param entity.User) error
	FindByID(ctx context.Context, id uint64) (*entity.View_User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	CountByRoleId(ctx context.Context, roleID uint64) (int64, error)
	DeleteByID(ctx context.Context, id, userId uint64) error
	List(ctx context.Context, param model.Query_UserList) ([]entity.View_UserList, model.PaginationMeta, error)
}

// =====================
// IMPLEMENTATION
// =====================

type userRepositoryImpl struct {
	log      *zap.Logger
	dbGetter transactor.DBGetter
}

func NewUserRepository(log *zap.Logger, dbGetter transactor.DBGetter) UserRepository {
	return &userRepositoryImpl{log: log, dbGetter: dbGetter}
}

func NewUserRepositoryStub() UserRepository {
	return &userRepositoryImpl{}
}

func (r *userRepositoryImpl) Insert(ctx context.Context, param entity.User) (uint64, error) {
	return 0, nil
}

func (r *userRepositoryImpl) UpdateOne(ctx context.Context, id uint64, param entity.User) error {
	return nil
}

func (r *userRepositoryImpl) FindByID(ctx context.Context, id uint64) (*entity.View_User, error) {
	return nil, nil
}

func (r *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	return nil, nil
}

func (r *userRepositoryImpl) CountByRoleId(ctx context.Context, roleID uint64) (int64, error) {
	return 0, nil
}

func (r *userRepositoryImpl) DeleteByID(ctx context.Context, id, userId uint64) error {
	return nil
}

func (r *userRepositoryImpl) List(ctx context.Context, param model.Query_UserList) ([]entity.View_UserList, model.PaginationMeta, error) {
	return nil, model.PaginationMeta{}, nil
}
