package handlers

import (
	"os"
	"strconv"

	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func removeTempFile(path string) error {
	return os.Remove(path)
}

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// =============================================================================
// DTOs
// =============================================================================

type updateProfileRequest struct {
	FullName *string `json:"full_name" validate:"omitempty,min=2,max=100"`
	Email    *string `json:"email"     validate:"omitempty,email,max=255"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=1"`
	NewPassword     string `json:"new_password"     validate:"required,password"`
}

// =============================================================================
// Handlers
// =============================================================================

// GetMe GET /users/me
func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	user, err := h.users.GetByID(c.UserContext(), userID)
	if err != nil {
		return err
	}

	return utils.Success(c, "", fiber.Map{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"full_name":  user.FullName,
		"avatar_url": user.AvatarURL,
		"role":       user.Role,
		"status":     user.Status,
		"storage": fiber.Map{
			"used":       user.StorageUsed,
			"quota":      user.StorageQuota,
			"percentage": user.StoragePercentage(),
		},
		"last_login_at": user.LastLoginAt,
		"created_at":    user.CreatedAt,
	})
}

// UpdateProfile PATCH /users/me
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	var req updateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	userID := middleware.GetUserID(c)
	user, err := h.users.UpdateProfile(c.UserContext(), userID, services.UpdateProfileInput{
		FullName: req.FullName,
		Email:    req.Email,
	}, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return err
	}

	return utils.Success(c, "Profile updated", fiber.Map{
		"id":        user.ID,
		"username":  user.Username,
		"email":     user.Email,
		"full_name": user.FullName,
		"status":    user.Status,
	})
}

// ChangePassword POST /users/me/change-password
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	var req changePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	userID := middleware.GetUserID(c)
	err := h.users.ChangePassword(c.UserContext(), userID, services.ChangePasswordInput{
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
		IPAddress:       c.IP(),
		UserAgent:       c.Get("User-Agent"),
	})
	if err != nil {
		return err
	}

	return utils.Success(c, "Password changed successfully. Please login again with your new password.", nil)
}

// GetStorage GET /users/me/storage
func (h *UserHandler) GetStorage(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	user, err := h.users.GetByID(c.UserContext(), userID)
	if err != nil {
		return err
	}

	return utils.Success(c, "", fiber.Map{
		"used":       user.StorageUsed,
		"quota":      user.StorageQuota,
		"percentage": user.StoragePercentage(),
		// files_count, folders_count akan ditambah di Phase 2
	})
}

// GetActivity GET /users/me/activity?page=1&per_page=20
func (h *UserHandler) GetActivity(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	userID := middleware.GetUserID(c)
	logs, total, err := h.users.GetActivityLog(c.UserContext(), userID, page, perPage)
	if err != nil {
		return err
	}

	out := make([]fiber.Map, 0, len(logs))
	for _, l := range logs {
		entry := fiber.Map{
			"id":         l.ID,
			"action":     l.Action,
			"created_at": l.CreatedAt,
		}
		if l.IPAddress != nil {
			entry["ip_address"] = *l.IPAddress
		}
		if l.UserAgent != nil {
			entry["user_agent"] = *l.UserAgent
		}
		if len(l.Metadata) > 0 {
			entry["metadata"] = l.Metadata
		}
		out = append(out, entry)
	}

	return utils.Paginated(c, out, page, perPage, total)
}

// =============================================================================
// Avatar
// =============================================================================

// UploadAvatar POST /users/me/avatar (multipart)
func (h *UserHandler) UploadAvatar(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return apperrors.ErrBadRequest("multipart form required")
	}
	files := form.File["avatar"]
	if len(files) == 0 {
		return apperrors.ErrBadRequest("avatar file is required")
	}
	fh := files[0]

	if fh.Size > h.users.AvatarMaxSize() {
		return apperrors.New(413, "FILE_TOO_LARGE", "Avatar must be smaller than 5MB")
	}

	// Save uploaded file ke temp dulu
	tempPath := "tmp_avatar_" + middleware.GetUserID(c).String() + ".tmp"
	if err := c.SaveFile(fh, tempPath); err != nil {
		return apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save upload")
	}
	defer func() {
		// Hapus temp file
		_ = removeTempFile(tempPath)
	}()

	mime := fh.Header.Get("Content-Type")
	userID := middleware.GetUserID(c)
	avatarPath, err := h.users.UploadAvatar(c.UserContext(), userID, tempPath, mime)
	if err != nil {
		return err
	}

	return utils.Success(c, "Avatar updated", fiber.Map{
		"avatar_url": avatarPath,
	})
}

// GetAvatar GET /users/me/avatar (own avatar)
func (h *UserHandler) GetAvatar(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	abs, err := h.users.GetAvatarPath(c.UserContext(), userID)
	if err != nil {
		return err
	}
	c.Set("Content-Type", "image/jpeg")
	return c.SendFile(abs, false)
}

// GetAvatarByID GET /users/:id/avatar (other user's avatar, auth required)
func (h *UserHandler) GetAvatarByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := parseUUID(idStr)
	if err != nil {
		return apperrors.ErrBadRequest("invalid user id")
	}
	abs, err := h.users.GetAvatarPath(c.UserContext(), id)
	if err != nil {
		return err
	}
	c.Set("Content-Type", "image/jpeg")
	return c.SendFile(abs, false)
}

// DeleteAvatar DELETE /users/me/avatar
func (h *UserHandler) DeleteAvatar(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if err := h.users.DeleteAvatar(c.UserContext(), userID); err != nil {
		return err
	}
	return utils.NoContent(c)
}
