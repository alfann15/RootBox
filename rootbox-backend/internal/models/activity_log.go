package models

import (
	"time"

	"github.com/google/uuid"
)

// Action constants untuk activity logs.
const (
	// User actions
	ActionUserRegister                = "user.register"
	ActionUserLogin                   = "user.login"
	ActionUserLogout                  = "user.logout"
	ActionUserLoginFailed             = "user.login_failed"
	ActionUserPasswordChanged         = "user.password_changed"
	ActionUserPasswordResetRequested  = "user.password_reset_requested"
	ActionUserPasswordResetCompleted  = "user.password_reset_completed"
	ActionUserEmailVerified           = "user.email_verified"
	ActionUserEmailResent             = "user.email_resent"
	ActionUserProfileUpdated          = "user.profile_updated"
	ActionUserEmailChanged            = "user.email_changed"
	ActionUserAvatarUpdated           = "user.avatar_updated"
)

// ActivityLog record di tabel activity_logs.
type ActivityLog struct {
	ID           uuid.UUID
	UserID       *uuid.UUID
	Action       string
	ResourceType *string
	ResourceID   *uuid.UUID
	IPAddress    *string
	UserAgent    *string
	Metadata     map[string]any
	CreatedAt    time.Time
}
