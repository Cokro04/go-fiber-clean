package user

import (
	"strconv"

	"go-fiber-clean/internal/model"
	"go-fiber-clean/internal/service"
	"go-fiber-clean/pkg/response"
	"go-fiber-clean/pkg/validator"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type Handler struct {
	log         *zap.Logger
	validator   validator.Validator
	userService service.UserService
}

func NewHandler(
	log *zap.Logger,
	validator validator.Validator,
	userService service.UserService,
) *Handler {
	return &Handler{
		log:         log,
		validator:   validator,
		userService: userService,
	}
}

func (h *Handler) logger(c *fiber.Ctx) *zap.Logger {
	if log, ok := c.Locals("logger").(*zap.Logger); ok {
		return log
	}
	return h.log
}

func (h *Handler) login(c *fiber.Ctx) error {
	log := h.logger(c)

	var request model.Request_UserLogin
	if err := c.BodyParser(&request); err != nil {
		log.Warn("login: failed parse body", zap.Error(err))
		return response.Error(c, err)
	}
	if err := h.validator.ValidateJson(request); err != nil {
		log.Warn("login: validation failed", zap.Error(err))
		return response.Error(c, err)
	}

	res, token, err := h.userService.Login(c.Context(), request)
	if err != nil {
		log.Error("login: service failed", zap.Error(err))
		return response.Error(c, err)
	}

	log.Info("login: success", zap.Any("user_id", res.ID))
	return response.Success(c, fiber.Map{
		"accessToken": token,
		"user":        res,
	})
}

func (h *Handler) list(c *fiber.Ctx) error {
	log := h.logger(c)

	var param model.Query_UserList
	if err := c.QueryParser(&param); err != nil {
		log.Warn("list: failed parse query", zap.Error(err))
		return response.Error(c, err)
	}

	res, meta, err := h.userService.List(c.Context(), param)
	if err != nil {
		log.Error("list: service failed", zap.Error(err))
		return response.Error(c, err)
	}

	if len(res) == 0 {
		res = make([]model.Response_UserListItem, 0)
	}
	log.Info("list: success")
	return response.SuccessPagination(c, res, meta)
}

func (h *Handler) detail(c *fiber.Ctx) error {
	log := h.logger(c)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Warn("detail: invalid id param", zap.Error(err))
		return response.Error(c, err)
	}

	res, err := h.userService.Detail(c.Context(), uint64(id))
	if err != nil {
		log.Error("detail: service failed", zap.Error(err), zap.Int("id", id))
		return response.Error(c, err)
	}

	log.Info("detail: success", zap.Int("id", id))
	return response.Success(c, res)
}

func (h *Handler) create(c *fiber.Ctx) error {
	log := h.logger(c)

	var request model.Request_UserCreate
	if err := c.BodyParser(&request); err != nil {
		log.Warn("create: failed parse body", zap.Error(err))
		return response.Error(c, err)
	}
	if err := h.validator.ValidateJson(request); err != nil {
		log.Warn("create: validation failed", zap.Error(err))
		return response.Error(c, err)
	}

	if err := h.userService.Create(c.Context(), request); err != nil {
		log.Error("create: service failed", zap.Error(err))
		return response.Error(c, err)
	}

	log.Info("create: success", zap.String("email", request.Email))
	return response.Success(c, nil)
}

func (h *Handler) update(c *fiber.Ctx) error {
	log := h.logger(c)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Warn("update: invalid id param", zap.Error(err))
		return response.Error(c, err)
	}

	var request model.Request_UserUpdate
	if err := c.BodyParser(&request); err != nil {
		log.Warn("update: failed parse body", zap.Error(err))
		return response.Error(c, err)
	}
	if err := h.validator.ValidateJson(request); err != nil {
		log.Warn("update: validation failed", zap.Error(err))
		return response.Error(c, err)
	}

	if err := h.userService.Update(c.Context(), uint64(id), request); err != nil {
		log.Error("update: service failed", zap.Error(err), zap.Int("id", id))
		return response.Error(c, err)
	}

	log.Info("update: success", zap.Int("id", id))
	return response.Success(c, nil)
}

func (h *Handler) delete(c *fiber.Ctx) error {
	log := h.logger(c)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Warn("delete: invalid id param", zap.Error(err))
		return response.Error(c, err)
	}

	var userId uint64
	if claim, ok := c.Locals("VAR_AUTH").(model.JWTClaim); ok && claim.UserID != "" {
		if parsed, err := strconv.ParseUint(claim.UserID, 10, 64); err == nil {
			userId = parsed
		}
	}

	if err := h.userService.Delete(c.Context(), uint64(id), userId); err != nil {
		log.Error("delete: service failed", zap.Error(err), zap.Int("id", id))
		return response.Error(c, err)
	}

	log.Info("delete: success", zap.Int("id", id))
	return response.Success(c, nil)
}
