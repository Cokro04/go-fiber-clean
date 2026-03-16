package bootstrap

import (
	"go-fiber-clean/internal/service"
	"go-fiber-clean/pkg/transactor"

	"go.uber.org/zap"
)

type Services struct {
	User service.UserService
	Role service.RoleService
}

func NewServices(log *zap.Logger, trans *transactor.Transactor, jwtSecret string, repos *Repositories) *Services {
	if trans == nil {
		log.Panic("Transactor is nil - DB connection required")
	}
	return &Services{
		User: service.NewUserService(log, trans, jwtSecret, repos.User, repos.Department, repos.Role),
		Role: service.NewRoleService(log, trans, repos.Role, repos.User),
	}
}
