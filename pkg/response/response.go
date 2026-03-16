package response

import (
	"errors"
	"net/http"

	"go-fiber-clean/internal/model"
	"go-fiber-clean/pkg/exceptions"
	"go-fiber-clean/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type responseBody struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// Success mengirim response sukses
func Success(c *fiber.Ctx, data interface{}) error {
	return c.Status(http.StatusOK).JSON(responseBody{
		Success: true,
		Message: "success",
		Data:    data,
	})
}

// SuccessPagination mengirim response sukses dengan pagination
func SuccessPagination(c *fiber.Ctx, data interface{}, meta model.PaginationMeta) error {
	return c.Status(http.StatusOK).JSON(responseBody{
		Success: true,
		Message: "success",
		Data:    data,
		Meta:    meta,
	})
}

// Error mengirim response error (untuk custom error handling di handler)
func Error(c *fiber.Ctx, err error) error {
	if except, ok := err.(exceptions.ExceptionError); ok {
		return c.Status(except.StatusCode()).JSON(responseBody{
			Success: false,
			Message: except.Error(),
		})
	}
	if except, ok := err.(validator.ValidationError); ok {
		return c.Status(http.StatusBadRequest).JSON(responseBody{
			Success: false,
			Message: except.Message,
			Data:    except.Field,
		})
	}
	return c.Status(http.StatusInternalServerError).JSON(responseBody{
		Success: false,
		Message: err.Error(),
	})
}

// DefaultErrorHandler — central error handler, satu tempat handle semua error
func DefaultErrorHandler(ctx *fiber.Ctx, err error) error {
	// ExceptionError (custom exceptions)
	if ex, ok := err.(exceptions.ExceptionError); ok {
		return ctx.Status(ex.StatusCode()).JSON(responseBody{
			Success: false,
			Message: ex.Error(),
			Data:    nil,
		})
	}
	// fiber.Error
	var fe *fiber.Error
	if errors.As(err, &fe) {
		msg := fe.Message
		if fe.Code == fiber.StatusNotFound {
			msg = "Path not found"
		}
		return ctx.Status(fe.Code).JSON(responseBody{
			Success: false,
			Message: msg,
			Data:    nil,
		})
	}
	// Unknown error — jangan expose detail di production
	return ctx.Status(fiber.StatusInternalServerError).JSON(responseBody{
		Success: false,
		Message: "Terjadi kesalahan pada server",
		Data:    nil,
	})
}
