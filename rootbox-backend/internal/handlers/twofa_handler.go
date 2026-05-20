package handlers

import (
	"encoding/base64"

	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
)

type TwoFAHandler struct {
	twofa *services.TwoFAService
	users *services.UserService
}

func NewTwoFAHandler(twofa *services.TwoFAService, users *services.UserService) *TwoFAHandler {
	return &TwoFAHandler{twofa: twofa, users: users}
}

type enable2FARequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

type disable2FARequest struct {
	Password string `json:"password" validate:"required,min=1"`
}

// GetStatus GET /users/me/2fa
func (h *TwoFAHandler) GetStatus(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	tfa, err := h.twofa.GetStatus(c.UserContext(), userID)
	if err != nil {
		return err
	}
	if tfa == nil {
		return utils.Success(c, "", fiber.Map{
			"enabled":               false,
			"setup_in_progress":     false,
			"backup_codes_remaining": 0,
		})
	}
	return utils.Success(c, "", fiber.Map{
		"enabled":               tfa.Enabled,
		"setup_in_progress":     !tfa.Enabled,
		"backup_codes_remaining": len(tfa.BackupCodes),
		"enabled_at":            tfa.EnabledAt,
		"last_used_at":          tfa.LastUsedAt,
	})
}

// Setup POST /users/me/2fa/setup
// Generate secret + QR code. Belum aktif sampai user verify.
func (h *TwoFAHandler) Setup(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	res, err := h.twofa.Setup(c.UserContext(), userID)
	if err != nil {
		return err
	}
	return utils.Success(c, "Scan the QR code with your authenticator app, then verify the code", fiber.Map{
		"secret":     res.Secret,
		"qr_code":    "data:image/png;base64," + base64.StdEncoding.EncodeToString(res.QRCodePNG),
		"uri":        res.URI,
	})
}

// Enable POST /users/me/2fa/enable
// Verify TOTP code lalu aktifkan 2FA. Return backup codes.
func (h *TwoFAHandler) Enable(c *fiber.Ctx) error {
	var req enable2FARequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Code must be 6 digits")
	}

	userID := middleware.GetUserID(c)
	codes, err := h.twofa.Enable(c.UserContext(), userID, req.Code)
	if err != nil {
		return err
	}

	return utils.Success(c, "2FA enabled. Save your backup codes safely!", fiber.Map{
		"enabled":      true,
		"backup_codes": codes,
	})
}

// Disable POST /users/me/2fa/disable
// Butuh password user untuk validasi (cegah session hijack disable 2FA).
func (h *TwoFAHandler) Disable(c *fiber.Ctx) error {
	var req disable2FARequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Password required")
	}

	userID := middleware.GetUserID(c)

	// Verify password user dulu via change-password style (re-use logic)
	user, err := h.users.GetByID(c.UserContext(), userID)
	if err != nil {
		return err
	}
	if !utils.VerifyPassword(user.PasswordHash, req.Password) {
		return apperrors.New(401, "INVALID_PASSWORD", "Incorrect password")
	}

	if err := h.twofa.Disable(c.UserContext(), userID); err != nil {
		return err
	}
	return utils.Success(c, "2FA disabled", nil)
}
