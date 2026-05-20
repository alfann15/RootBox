package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
)

// AuthHandler menampung handler untuk endpoint /auth/*.
type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// =============================================================================
// Request DTOs
// =============================================================================

type registerRequest struct {
	Username string `json:"username" validate:"required,username"`
	Email    string `json:"email"    validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,password"`
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
}

type loginRequest struct {
	Identifier string `json:"identifier" validate:"required,min=3,max=255"`
	Password   string `json:"password"   validate:"required,min=1,max=72"`
	TOTPCode   string `json:"totp_code"  validate:"omitempty,min=6,max=12"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type resendVerificationRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type forgotPasswordRequest struct {
	Identifier string `json:"identifier" validate:"required,min=3,max=255"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"        validate:"required"`
	NewPassword string `json:"new_password" validate:"required,password"`
}

// =============================================================================
// Handlers
// =============================================================================

// Register POST /auth/register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	user, err := h.auth.Register(c.UserContext(), services.RegisterInput{
		Username:  req.Username,
		Email:     req.Email,
		Password:  req.Password,
		FullName:  req.FullName,
		IPAddress: c.IP(),
		UserAgent: c.Get("User-Agent"),
	})
	if err != nil {
		return err
	}

	return utils.Created(c, "Registration successful. Please check your email to verify your account.", fiber.Map{
		"user": fiber.Map{
			"id":        user.ID,
			"username":  user.Username,
			"email":     user.Email,
			"full_name": user.FullName,
			"status":    user.Status,
		},
	})
}

// Login POST /auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	result, err := h.auth.Login(c.UserContext(), services.LoginInput{
		Identifier: req.Identifier,
		Password:   req.Password,
		TOTPCode:   req.TOTPCode,
		IPAddress:  c.IP(),
		UserAgent:  c.Get("User-Agent"),
	})
	if err != nil {
		return err
	}

	// Kalau 2FA required, return tanpa token
	if result.TwoFactorRequired {
		return utils.Success(c, "Two-factor authentication required", fiber.Map{
			"two_factor_required": true,
		})
	}

	return utils.Success(c, "Login successful", fiber.Map{
		"user": fiber.Map{
			"id":         result.User.ID,
			"username":   result.User.Username,
			"email":      result.User.Email,
			"full_name":  result.User.FullName,
			"role":       result.User.Role,
			"status":     result.User.Status,
			"avatar_url": result.User.AvatarURL,
			"storage": fiber.Map{
				"used":       result.User.StorageUsed,
				"quota":      result.User.StorageQuota,
				"percentage": result.User.StoragePercentage(),
			},
			"last_login_at": result.User.LastLoginAt,
			"created_at":    result.User.CreatedAt,
		},
		"tokens": fiber.Map{
			"access_token":  result.AccessToken,
			"refresh_token": result.RefreshToken,
			"expires_in":    result.ExpiresIn,
		},
	})
}

// Logout POST /auth/logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}

	uid := getUserIDPtr(c)
	if err := h.auth.Logout(c.UserContext(), req.RefreshToken, uid, c.IP(), c.Get("User-Agent")); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// Refresh POST /auth/refresh
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}

	result, err := h.auth.RefreshToken(c.UserContext(), req.RefreshToken, c.IP(), c.Get("User-Agent"))
	if err != nil {
		return err
	}

	return utils.Success(c, "", fiber.Map{
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"expires_in":    result.ExpiresIn,
	})
}

// VerifyEmail GET /auth/verify-email?token=xxx
func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return apperrors.ErrInvalidToken
	}
	if err := h.auth.VerifyEmail(c.UserContext(), token); err != nil {
		return err
	}
	return utils.Success(c, "Email verified successfully", nil)
}

// ResendVerification POST /auth/resend-verification
func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	var req resendVerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}

	if err := h.auth.ResendVerification(c.UserContext(), req.Email); err != nil {
		return err
	}
	return utils.Success(c, "Verification email sent", nil)
}

// ForgotPassword POST /auth/forgot-password
func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req forgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}

	_ = h.auth.ForgotPassword(c.UserContext(), req.Identifier, c.IP(), c.Get("User-Agent"))
	return utils.Success(c, "If the account exists, a reset link has been sent to the email", nil)
}

// ResetPassword POST /auth/reset-password
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req resetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}

	if err := h.auth.ResetPassword(c.UserContext(), req.Token, req.NewPassword, c.IP(), c.Get("User-Agent")); err != nil {
		return err
	}
	return utils.Success(c, "Password reset successful. Please login with new password.", nil)
}
