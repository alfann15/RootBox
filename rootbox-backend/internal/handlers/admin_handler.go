package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AdminHandler struct {
	admin     *services.AdminService
	analytics *services.AnalyticsService
	settings  *services.SettingsService
}

func NewAdminHandler(
	admin *services.AdminService,
	analytics *services.AnalyticsService,
	settings *services.SettingsService,
) *AdminHandler {
	return &AdminHandler{admin: admin, analytics: analytics, settings: settings}
}

// =============================================================================
// DTOs
// =============================================================================

type adminCreateUserRequest struct {
	Username string `json:"username"  validate:"required,username"`
	Email    string `json:"email"     validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required,password"`
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
	Role     string `json:"role"      validate:"omitempty,oneof=user admin"`
	Quota    int64  `json:"quota"     validate:"omitempty,min=0"`
}

type adminUpdateUserRequest struct {
	FullName *string `json:"full_name" validate:"omitempty,min=2,max=100"`
	Email    *string `json:"email"     validate:"omitempty,email,max=255"`
	Role     *string `json:"role"      validate:"omitempty,oneof=user admin"`
}

type adminSuspendRequest struct {
	Reason string `json:"reason"`
}

type adminQuotaRequest struct {
	Quota int64 `json:"quota" validate:"required,min=0"`
}

// =============================================================================
// User Management
// =============================================================================

// ListUsers GET /admin/users
func (h *AdminHandler) ListUsers(c *fiber.Ctx) error {
	in := services.ListUsersInput{
		Status:  c.Query("status"),
		Search:  c.Query("search"),
		Page:    atoi(c.Query("page", "1"), 1),
		PerPage: atoi(c.Query("per_page", "20"), 20),
	}

	users, total, err := h.admin.ListUsers(c.UserContext(), in)
	if err != nil {
		return err
	}

	out := make([]fiber.Map, 0, len(users))
	for i := range users {
		out = append(out, h.userToMap(&users[i]))
	}
	return utils.Paginated(c, out, in.Page, in.PerPage, total)
}

// GetUser GET /admin/users/:id
func (h *AdminHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	user, err := h.admin.GetUser(c.UserContext(), id)
	if err != nil {
		return err
	}
	return utils.Success(c, "", h.userToMap(user))
}

// CreateUser POST /admin/users
func (h *AdminHandler) CreateUser(c *fiber.Ctx) error {
	var req adminCreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	user, err := h.admin.CreateUser(c.UserContext(), services.CreateUserInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Role:     req.Role,
		Quota:    req.Quota,
	})
	if err != nil {
		return err
	}
	return utils.Created(c, "User created", h.userToMap(user))
}

// UpdateUser PATCH /admin/users/:id
func (h *AdminHandler) UpdateUser(c *fiber.Ctx) error {
	var req adminUpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}

	if req.Role != nil {
		if err := h.admin.UpdateRole(c.UserContext(), id, *req.Role); err != nil {
			return err
		}
	}
	// Note: full_name & email update via different endpoint atau langsung repo (skip untuk skema sederhana)

	user, err := h.admin.GetUser(c.UserContext(), id)
	if err != nil {
		return err
	}
	return utils.Success(c, "User updated", h.userToMap(user))
}

// Suspend POST /admin/users/:id/suspend
func (h *AdminHandler) Suspend(c *fiber.Ctx) error {
	var req adminSuspendRequest
	_ = c.BodyParser(&req)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	if err := h.admin.Suspend(c.UserContext(), id, req.Reason); err != nil {
		return err
	}
	return utils.Success(c, "User suspended", nil)
}

// Activate POST /admin/users/:id/activate
func (h *AdminHandler) Activate(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	if err := h.admin.Activate(c.UserContext(), id); err != nil {
		return err
	}
	return utils.Success(c, "User activated", nil)
}

// UpdateQuota PATCH /admin/users/:id/quota
func (h *AdminHandler) UpdateQuota(c *fiber.Ctx) error {
	var req adminQuotaRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	if err := h.admin.UpdateQuota(c.UserContext(), id, req.Quota); err != nil {
		return err
	}
	return utils.Success(c, "Quota updated", fiber.Map{"quota": req.Quota})
}

// DeleteUser DELETE /admin/users/:id
func (h *AdminHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}

	// Cegah admin delete dirinya sendiri
	currentUserID := middleware.GetUserID(c)
	if id == currentUserID {
		return apperrors.ErrBadRequest("cannot delete yourself")
	}

	if err := h.admin.DeleteUser(c.UserContext(), id); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// ResetPassword POST /admin/users/:id/reset-password
func (h *AdminHandler) ResetPassword(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	if err := h.admin.AdminResetPassword(c.UserContext(), id); err != nil {
		return err
	}
	return utils.Success(c, "Reset password email sent to user", nil)
}

// =============================================================================
// Analytics
// =============================================================================

// Analytics GET /admin/analytics
func (h *AdminHandler) Analytics(c *fiber.Ctx) error {
	a, err := h.analytics.Get(c.UserContext())
	if err != nil {
		return err
	}
	return utils.Success(c, "", a)
}

// ActivityLog GET /admin/activity-log
func (h *AdminHandler) ActivityLog(c *fiber.Ctx) error {
	page := atoi(c.Query("page", "1"), 1)
	perPage := atoi(c.Query("per_page", "50"), 50)

	var userIDStr *string
	if v := c.Query("user_id"); v != "" {
		userIDStr = &v
	}

	logs, total, err := h.analytics.GetActivityLog(c.UserContext(), services.ActivityLogParams{
		UserID: userIDStr,
		Action: c.Query("action"),
		Limit:  perPage,
		Offset: (page - 1) * perPage,
	})
	if err != nil {
		return err
	}

	out := make([]fiber.Map, 0, len(logs))
	for i := range logs {
		entry := fiber.Map{
			"id":         logs[i].ID,
			"action":     logs[i].Action,
			"created_at": logs[i].CreatedAt,
		}
		if logs[i].UserID != nil {
			entry["user"] = fiber.Map{
				"id":       *logs[i].UserID,
				"username": logs[i].Username,
			}
		}
		if logs[i].IPAddress != nil {
			entry["ip_address"] = *logs[i].IPAddress
		}
		if logs[i].UserAgent != nil {
			entry["user_agent"] = *logs[i].UserAgent
		}
		if len(logs[i].Metadata) > 0 {
			entry["metadata"] = logs[i].Metadata
		}
		out = append(out, entry)
	}
	return utils.Paginated(c, out, page, perPage, total)
}

// =============================================================================
// Settings
// =============================================================================

// GetSettings GET /admin/settings
func (h *AdminHandler) GetSettings(c *fiber.Ctx) error {
	settings, err := h.settings.GetAll(c.UserContext())
	if err != nil {
		return err
	}
	return utils.Success(c, "", settings)
}

// UpdateSettings PATCH /admin/settings
func (h *AdminHandler) UpdateSettings(c *fiber.Ctx) error {
	var updates map[string]any
	if err := c.BodyParser(&updates); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if len(updates) == 0 {
		return apperrors.ErrBadRequest("no settings to update")
	}

	userID := middleware.GetUserID(c)
	if err := h.settings.Update(c.UserContext(), updates, &userID); err != nil {
		return err
	}

	settings, _ := h.settings.GetAll(c.UserContext())
	return utils.Success(c, "Settings updated", settings)
}

// =============================================================================
// Mappers
// =============================================================================

func (h *AdminHandler) userToMap(u *models.User) fiber.Map {
	return fiber.Map{
		"id":         u.ID,
		"username":   u.Username,
		"email":      u.Email,
		"full_name":  u.FullName,
		"role":       u.Role,
		"status":     u.Status,
		"avatar_url": u.AvatarURL,
		"storage": fiber.Map{
			"used":       u.StorageUsed,
			"quota":      u.StorageQuota,
			"percentage": u.StoragePercentage(),
		},
		"last_login_at": u.LastLoginAt,
		"created_at":    u.CreatedAt,
	}
}
