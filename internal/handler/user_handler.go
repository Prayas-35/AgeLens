package handler

import (
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"

	"github.com/Prayas-35/AgeLens/internal/models"
	"github.com/Prayas-35/AgeLens/internal/service"
)

// UserHandler handles HTTP requests for user management
type UserHandler struct {
	svc service.UserService
}

// NewUserHandler creates an instance of UserHandler
func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Create handles POST /users
func (h *UserHandler) Create(c fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON payload: " + err.Error(),
		})
	}

	u, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "validation failed",
				"details": formatValidationErrors(valErrs),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create user: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(u)
}

// GetByID handles GET /users/:id
func (h *UserHandler) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	u, err := h.svc.GetUserByID(c.Context(), int32(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve user: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(u)
}

// Update handles PUT /users/:id
func (h *UserHandler) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	var req models.UpdateUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON payload: " + err.Error(),
		})
	}

	u, err := h.svc.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "validation failed",
				"details": formatValidationErrors(valErrs),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update user: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(u)
}

// Delete handles DELETE /users/:id
func (h *UserHandler) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	err = h.svc.DeleteUser(c.Context(), int32(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete user: " + err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// List handles GET /users
func (h *UserHandler) List(c fiber.Ctx) error {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")

	var users []models.User
	var err error

	if limitStr != "" || offsetStr != "" {
		limit := int64(10)
		offset := int64(0)
		if limitStr != "" {
			if l, e := strconv.ParseInt(limitStr, 10, 32); e == nil && l > 0 {
				limit = l
			}
		}
		if offsetStr != "" {
			if o, e := strconv.ParseInt(offsetStr, 10, 32); e == nil && o >= 0 {
				offset = o
			}
		}
		users, err = h.svc.ListUsersPaginated(c.Context(), int32(limit), int32(offset))
	} else {
		users, err = h.svc.ListUsers(c.Context())
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list users: " + err.Error(),
		})
	}

	if users == nil {
		users = []models.User{}
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

func formatValidationErrors(errs validator.ValidationErrors) map[string]string {
	fields := make(map[string]string)
	for _, err := range errs {
		fields[err.Field()] = err.Tag() + " " + err.Param()
	}
	return fields
}
