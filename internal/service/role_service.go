package service

import (
	"context"
	"strings"
	"time"

	"go-fiber-clean/internal/entity"
	"go-fiber-clean/internal/model"
	"go-fiber-clean/internal/repository"
	"go-fiber-clean/pkg/exceptions"
	"go-fiber-clean/pkg/transactor"

	"go.uber.org/zap"
	"gopkg.in/guregu/null.v4"
)

// =====================
// INTERFACE
// =====================

type RoleService interface {
	Create(ctx context.Context, param model.Request_RoleCreate) error
	Update(ctx context.Context, id uint64, param model.Request_RoleCreate) error
	Detail(ctx context.Context, id uint64) (*model.RoleDetail, error)
	List(ctx context.Context, param model.Query_RoleList) ([]model.Response_RoleList, model.PaginationMeta, error)
	Delete(ctx context.Context, id, userId uint64) error
	ListPrivileges(ctx context.Context) ([]*model.Field_RoleDetail_Privilege, error)
}

// =====================
// IMPLEMENTATION
// =====================

func NewRoleService(log *zap.Logger, trans *transactor.Transactor, roleRepo repository.RoleRepository, userRepo repository.UserRepository) RoleService {
	return &roleServiceImpl{
		log:        log,
		transactor: trans,
		roleRepo:   roleRepo,
		userRepo:   userRepo,
	}
}

type roleServiceImpl struct {
	log        *zap.Logger
	transactor *transactor.Transactor
	roleRepo   repository.RoleRepository
	userRepo   repository.UserRepository
}

// --- Implementation ---

func (s *roleServiceImpl) Create(ctx context.Context, param model.Request_RoleCreate) error {
	now := time.Now()
	data := entity.Role{
		Name:   strings.TrimSpace(param.Name),
		Status: param.Status,
		Default: entity.Default{CreatedAt: null.TimeFrom(now), UpdatedAt: null.TimeFrom(now)},
	}
	var privs []entity.RolePrivilege
	for _, p := range param.Privileges {
		privs = append(privs, entity.RolePrivilege{PrivilegeId: p.PrivilegeId, Status: p.Status})
	}
	err := s.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		id, err := s.roleRepo.Insert(ctx, data)
		if err != nil {
			return err
		}
		for i := range privs {
			privs[i].RoleId = id
		}
		return s.roleRepo.MassInsertRolePrivileges(ctx, privs)
	})
	if err != nil {
		s.log.Error("Create role failed", zap.Error(err), zap.String("name", param.Name))
		return exceptions.NewInternalError("Terjadi kesalahan saat membuat role")
	}
	return nil
}

func (s *roleServiceImpl) Update(ctx context.Context, id uint64, param model.Request_RoleCreate) error {
	data, err := s.roleRepo.FindByID(ctx, id)
	if err != nil || data == nil {
		return exceptions.NewNotFoundError("Role tidak ditemukan")
	}
	now := time.Now()
	update := *data
	update.Name = strings.TrimSpace(param.Name)
	update.Status = param.Status
	update.UpdatedAt = null.TimeFrom(now)
	existing, _ := s.roleRepo.ListRolePrivilegeByRoleId(ctx, id)
	txErr := s.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.roleRepo.UpdateOne(ctx, id, update); err != nil {
			return err
		}
		for i, p := range param.Privileges {
			if i < len(existing) {
				if existing[i].PrivilegeId != p.PrivilegeId {
					_ = s.roleRepo.DeleteRolePrivilege(ctx, id, existing[i].PrivilegeId)
					_ = s.roleRepo.InsertRolePrivilege(ctx, entity.RolePrivilege{RoleId: id, PrivilegeId: p.PrivilegeId, Status: p.Status})
				} else {
					_ = s.roleRepo.UpdateRolePrivilege(ctx, id, p.PrivilegeId, p.Status)
				}
			} else {
				_ = s.roleRepo.InsertRolePrivilege(ctx, entity.RolePrivilege{RoleId: id, PrivilegeId: p.PrivilegeId, Status: p.Status})
			}
		}
		for i := len(param.Privileges); i < len(existing); i++ {
			_ = s.roleRepo.DeleteRolePrivilege(ctx, id, existing[i].PrivilegeId)
		}
		return nil
	})
	if txErr != nil {
		s.log.Error("Update role failed", zap.Error(txErr), zap.Uint64("id", id))
		return exceptions.NewInternalError("Terjadi kesalahan saat mengupdate role")
	}
	return nil
}

func (s *roleServiceImpl) Detail(ctx context.Context, id uint64) (*model.RoleDetail, error) {
	data, err := s.roleRepo.FindByID(ctx, id)
	if err != nil || data == nil {
		return nil, exceptions.NewNotFoundError("Role tidak ditemukan")
	}
	privs, _ := s.roleRepo.ListRolePrivilegeByRoleId(ctx, id)
	result := &model.RoleDetail{
		ID: data.Id, Name: data.Name, Status: data.Status,
		Default: model.Default{CreatedAt: data.CreatedAt.Time, UpdatedAt: data.UpdatedAt.Time},
	}
	for _, p := range privs {
		result.Privileges = append(result.Privileges, &model.Field_RoleDetail_Privilege{
			PrivilegeId: p.PrivilegeId, FeatureName: p.Feature, Status: p.Status,
		})
	}
	return result, nil
}

func (s *roleServiceImpl) List(ctx context.Context, param model.Query_RoleList) ([]model.Response_RoleList, model.PaginationMeta, error) {
	roles, meta, err := s.roleRepo.List(ctx, param)
	if err != nil {
		s.log.Error("List role failed", zap.Error(err))
		return nil, model.PaginationMeta{}, exceptions.NewInternalError("Terjadi kesalahan saat mengambil data role")
	}
	result := make([]model.Response_RoleList, len(roles))
	for i, r := range roles {
		result[i] = model.Response_RoleList{ID: r.Id, Name: r.Name, Status: r.Status}
	}
	return result, meta, nil
}

func (s *roleServiceImpl) Delete(ctx context.Context, id, userId uint64) error {
	count, _ := s.userRepo.CountByRoleId(ctx, id)
	if count > 0 {
		return exceptions.NewConflictError("Role tidak dapat dihapus karena masih digunakan")
	}
	return s.roleRepo.DeleteByID(ctx, id, userId)
}

func (s *roleServiceImpl) ListPrivileges(ctx context.Context) ([]*model.Field_RoleDetail_Privilege, error) {
	all, err := s.roleRepo.ListPrivilege(ctx)
	if err != nil {
		s.log.Error("ListPrivileges failed", zap.Error(err))
		return nil, exceptions.NewInternalError("Terjadi kesalahan saat mengambil data privilege")
	}
	result := make([]*model.Field_RoleDetail_Privilege, len(all))
	for i, p := range all {
		result[i] = &model.Field_RoleDetail_Privilege{PrivilegeId: p.Id, Status: 0}
	}
	return result, nil
}
