package repository

import (
	"context"

	"go-fiber-clean/internal/entity"
	"go-fiber-clean/pkg/transactor"

	"go.uber.org/zap"
)

type DepartmentRepository interface {
	FindByID(ctx context.Context, id uint64) (*entity.Department, error)
}

type departmentRepositoryImpl struct {
	log      *zap.Logger
	dbGetter transactor.DBGetter
}

func NewDepartmentRepository(log *zap.Logger, dbGetter transactor.DBGetter) DepartmentRepository {
	return &departmentRepositoryImpl{log: log, dbGetter: dbGetter}
}

func NewDepartmentRepositoryStub() DepartmentRepository {
	return &departmentRepositoryImpl{}
}

func (r *departmentRepositoryImpl) FindByID(ctx context.Context, id uint64) (*entity.Department, error) {
	return nil, nil
}
