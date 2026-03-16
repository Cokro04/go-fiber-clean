package service

import (
	"context"
	"strconv"
	"time"

	"go-fiber-clean/internal/entity"
	"go-fiber-clean/internal/model"
	"go-fiber-clean/internal/repository"
	"go-fiber-clean/pkg/exceptions"
	"go-fiber-clean/pkg/transactor"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/guregu/null.v4"
)

// =====================
// INTERFACE
// =====================

type UserService interface {
	Create(ctx context.Context, param model.Request_UserCreate) error
	Login(ctx context.Context, param model.Request_UserLogin) (*model.Response_UserDetail, string, error)
	VerifyAuthToken(ctx context.Context, token string) (isValid bool, userId uint64)
	Delete(ctx context.Context, id, userId uint64) error
	List(ctx context.Context, param model.Query_UserList) ([]model.Response_UserListItem, model.PaginationMeta, error)
	Detail(ctx context.Context, id uint64) (*model.Response_UserDetail, error)
	Update(ctx context.Context, id uint64, param model.Request_UserUpdate) error
}

// =====================
// IMPLEMENTATION
// =====================

func NewUserService(
	log *zap.Logger,
	trans *transactor.Transactor,
	jwtSecret string,
	userRepo repository.UserRepository,
	departmentRepo repository.DepartmentRepository,
	roleRepo repository.RoleRepository,
) UserService {
	return &userServiceImpl{
		log:            log,
		transactor:     trans,
		jwtSecret:      []byte(jwtSecret),
		userRepo:       userRepo,
		departmentRepo: departmentRepo,
		roleRepo:       roleRepo,
	}
}

type userServiceImpl struct {
	log            *zap.Logger
	transactor     *transactor.Transactor
	jwtSecret      []byte
	userRepo       repository.UserRepository
	departmentRepo repository.DepartmentRepository
	roleRepo       repository.RoleRepository
}

// --- Implementation methods ---

func (s *userServiceImpl) Create(ctx context.Context, param model.Request_UserCreate) error {
	now := time.Now()
	if existing, _ := s.userRepo.FindByEmail(ctx, param.Email); existing != nil {
		return exceptions.NewConflictError("Email ini sudah dipakai")
	}
	if role, _ := s.roleRepo.FindByID(ctx, uint64(param.RoleId)); role == nil {
		return exceptions.NewNotFoundError("Role tidak ditemukan")
	}
	password, _ := bcrypt.GenerateFromPassword([]byte(param.Password), bcrypt.DefaultCost)
	data := entity.User{
		Name: param.Name, Email: param.Email, Password: string(password), Status: param.Status,
		DepartmentId: null.NewInt(param.DepartmentId, param.DepartmentId > 0),
		RoleId:       null.IntFrom(param.RoleId),
		Default:      entity.Default{CreatedAt: null.TimeFrom(now), UpdatedAt: null.TimeFrom(now)},
	}
	err := s.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		_, err := s.userRepo.Insert(ctx, data)
		return err
	})
	if err != nil {
		s.log.Error("Create user failed", zap.Error(err), zap.String("email", param.Email))
		return exceptions.NewInternalError("Terjadi kesalahan saat membuat user")
	}
	return nil
}

func (s *userServiceImpl) Login(ctx context.Context, param model.Request_UserLogin) (*model.Response_UserDetail, string, error) {
	user, err := s.userRepo.FindByEmail(ctx, param.Email)
	if err != nil || user == nil {
		return nil, "", exceptions.ErrUnauthenticated
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(param.Password)) != nil {
		return nil, "", exceptions.ErrUnauthenticated
	}
	token, err := s.generateJWT(*user)
	if err != nil {
		s.log.Error("Login: generate JWT failed", zap.Error(err), zap.String("email", param.Email))
		return nil, "", exceptions.NewInternalError("Terjadi kesalahan saat membuat token")
	}
	detail, err := s.Detail(ctx, user.Id)
	if err != nil {
		return nil, "", exceptions.ErrUnauthenticated
	}
	return detail, token, nil
}

func (s *userServiceImpl) generateJWT(user entity.User) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    "go-fiber-clean",
		Subject:   strconv.FormatUint(user.Id, 10),
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        uuid.NewString(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *userServiceImpl) VerifyAuthToken(ctx context.Context, token string) (bool, uint64) {
	t, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, exceptions.ErrUnauthenticated
		}
		return s.jwtSecret, nil
	})
	if err != nil || !t.Valid {
		return false, 0
	}
	uid, _ := strconv.ParseUint(t.Claims.(*jwt.RegisteredClaims).Subject, 10, 64)
	return true, uid
}

func (s *userServiceImpl) Delete(ctx context.Context, id, userId uint64) error {
	err := s.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return s.userRepo.DeleteByID(ctx, id, userId)
	})
	if err != nil {
		s.log.Error("Delete user failed", zap.Error(err), zap.Uint64("id", id))
		return exceptions.NewInternalError("Terjadi kesalahan saat menghapus user")
	}
	return nil
}

func (s *userServiceImpl) List(ctx context.Context, param model.Query_UserList) ([]model.Response_UserListItem, model.PaginationMeta, error) {
	users, meta, err := s.userRepo.List(ctx, param)
	if err != nil {
		s.log.Error("List user failed", zap.Error(err))
		return nil, model.PaginationMeta{}, exceptions.NewInternalError("Terjadi kesalahan saat mengambil data user")
	}
	result := make([]model.Response_UserListItem, len(users))
	for i, u := range users {
		result[i] = model.Response_UserListItem{
			Id: u.Id, Name: u.Name, Email: u.Email.String, Status: u.Status,
			Department: u.Department.String, Role: u.Role.String,
		}
	}
	return result, meta, nil
}

func (s *userServiceImpl) Detail(ctx context.Context, id uint64) (*model.Response_UserDetail, error) {
	data, err := s.userRepo.FindByID(ctx, id)
	if err != nil || data == nil {
		return nil, exceptions.NewNotFoundError("User tidak ditemukan")
	}
	return &model.Response_UserDetail{
		ID: data.Id, Name: data.Name, Email: data.Email, Status: data.Status,
		Role: data.RoleName.String, Department: data.DepartmentName.String,
		RoleId: data.RoleId.Ptr(),
		Default: model.Default{CreatedAt: data.CreatedAt.Time, UpdatedAt: data.UpdatedAt.Time},
	}, nil
}

func (s *userServiceImpl) Update(ctx context.Context, id uint64, param model.Request_UserUpdate) error {
	data, err := s.userRepo.FindByID(ctx, id)
	if err != nil || data == nil {
		return exceptions.NewNotFoundError("User tidak ditemukan")
	}
	if existing, _ := s.userRepo.FindByEmail(ctx, param.Email); existing != nil && existing.Id != id {
		return exceptions.NewConflictError("Email ini sudah dipakai")
	}
	if role, _ := s.roleRepo.FindByID(ctx, uint64(param.RoleId)); role == nil {
		return exceptions.NewNotFoundError("Role tidak ditemukan")
	}
	now := time.Now()
	update := data.User
	update.Name, update.Email, update.Status = data.Name, param.Email, param.Status
	update.DepartmentId = null.NewInt(param.DepartmentId, param.DepartmentId > 0)
	update.RoleId = null.IntFrom(param.RoleId)
	update.UpdatedAt = null.TimeFrom(now)
	if param.Password != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(param.Password), bcrypt.DefaultCost)
		update.Password = string(hash)
	}
	txErr := s.transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		return s.userRepo.UpdateOne(ctx, id, update)
	})
	if txErr != nil {
		s.log.Error("Update user failed", zap.Error(txErr), zap.Uint64("id", id))
		return exceptions.NewInternalError("Terjadi kesalahan saat mengupdate user")
	}
	return nil
}
