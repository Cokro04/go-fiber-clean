package bootstrap

import (
	"go-fiber-clean/internal/repository"
	"go-fiber-clean/pkg/transactor"

	"go.uber.org/zap"
)

type Repositories struct {
	User       repository.UserRepository
	Role       repository.RoleRepository
	Department repository.DepartmentRepository
}

func NewRepositories(log *zap.Logger, dbGetter transactor.DBGetter) *Repositories {
	if dbGetter == nil {
		panic("DBGetter is nil - DB connection required")
	}
	return &Repositories{
		User:       repository.NewUserRepository(log, dbGetter),
		Role:       repository.NewRoleRepository(log, dbGetter),
		Department: repository.NewDepartmentRepository(log, dbGetter),
	}
}
