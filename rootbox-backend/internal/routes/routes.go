package routes

import (
	"github.com/alfanzaid/rootbox-backend/internal/handlers"
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

// Handlers berisi semua handler aplikasi.
type Handlers struct {
	Health *handlers.HealthHandler
	Auth   *handlers.AuthHandler
	User   *handlers.UserHandler
	Folder *handlers.FolderHandler
	File   *handlers.FileHandler
	Upload *handlers.UploadHandler
	Share  *handlers.ShareHandler
	Trash  *handlers.TrashHandler
	Search *handlers.SearchHandler
	Admin  *handlers.AdminHandler
	TwoFA  *handlers.TwoFAHandler
}

// Setup mendaftarkan semua route ke Fiber app.
func Setup(app *fiber.App, h *Handlers, jwtMgr *utils.JWTManager) {
	app.Get("/health", h.Health.Check)
	app.Get("/ping", h.Health.Ping)

	v1 := app.Group("/api/v1")
	v1.Get("/health", h.Health.Check)

	// Rate limit khusus untuk auth endpoint (5 req/min per IP)
	authRateLimit := middleware.AuthRateLimit(5)

	// ===== Auth (public) =====
	auth := v1.Group("/auth")
	auth.Post("/register", authRateLimit, h.Auth.Register)
	auth.Post("/login", authRateLimit, h.Auth.Login)
	auth.Post("/refresh", h.Auth.Refresh)
	auth.Get("/verify-email", h.Auth.VerifyEmail)
	auth.Post("/resend-verification", authRateLimit, h.Auth.ResendVerification)
	auth.Post("/forgot-password", authRateLimit, h.Auth.ForgotPassword)
	auth.Post("/reset-password", authRateLimit, h.Auth.ResetPassword)
	auth.Post("/logout", h.Auth.Logout)

	// ===== Public Share Access (no auth) =====
	publicShare := v1.Group("/s")
	publicShare.Get("/:token", h.Share.PublicGet)
	publicShare.Post("/:token/verify", h.Share.PublicVerifyPassword)
	publicShare.Get("/:token/preview", h.Share.PublicPreview)
	publicShare.Get("/:token/download", h.Share.PublicDownload)
	publicShare.Get("/:token/thumbnail/:file_id", h.Share.PublicThumbnail)
	publicShare.Get("/:token/folder/:id", h.Share.PublicListFolder)

	authRequired := middleware.AuthRequired(jwtMgr)
	adminOnly := middleware.AdminOnly()

	// ===== User =====
	users := v1.Group("/users", authRequired)
	users.Get("/me", h.User.GetMe)
	users.Patch("/me", h.User.UpdateProfile)
	users.Post("/me/change-password", h.User.ChangePassword)
	users.Get("/me/storage", h.User.GetStorage)
	users.Get("/me/activity", h.User.GetActivity)
	users.Post("/me/avatar", h.User.UploadAvatar)
	users.Get("/me/avatar", h.User.GetAvatar)
	users.Delete("/me/avatar", h.User.DeleteAvatar)

	// 2FA (sebelum /:id/avatar agar tidak conflict)
	users.Get("/me/2fa", h.TwoFA.GetStatus)
	users.Post("/me/2fa/setup", h.TwoFA.Setup)
	users.Post("/me/2fa/enable", h.TwoFA.Enable)
	users.Post("/me/2fa/disable", h.TwoFA.Disable)

	users.Get("/:id/avatar", h.User.GetAvatarByID)

	// ===== Folders =====
	folders := v1.Group("/folders", authRequired)
	folders.Post("/", h.Folder.Create)
	folders.Get("/", h.Folder.ListRoot)
	folders.Get("/:id", h.Folder.GetContents)
	folders.Patch("/:id", h.Folder.Rename)
	folders.Post("/:id/move", h.Folder.Move)
	folders.Delete("/:id", h.Folder.Delete)

	// ===== Files =====
	files := v1.Group("/files", authRequired)
	files.Post("/upload/init", h.Upload.Init)
	files.Post("/upload/:id/chunk", h.Upload.Chunk)
	files.Post("/upload/:id/complete", h.Upload.Complete)
	files.Delete("/upload/:id", h.Upload.Cancel)
	files.Post("/upload", h.File.Upload)
	files.Post("/bulk", h.File.Bulk)
	files.Get("/", h.File.List)
	files.Get("/:id", h.File.Get)
	files.Get("/:id/download", h.File.Download)
	files.Get("/:id/preview", h.File.Preview)
	files.Get("/:id/thumbnail", h.File.Thumbnail)
	files.Patch("/:id", h.File.Rename)
	files.Post("/:id/move", h.File.Move)
	files.Post("/:id/copy", h.File.Copy)
	files.Delete("/:id", h.File.Delete)

	// ===== Shares =====
	shares := v1.Group("/shares", authRequired)
	shares.Post("/", h.Share.Create)
	shares.Get("/", h.Share.List)
	shares.Patch("/:id", h.Share.Update)
	shares.Delete("/:id", h.Share.Revoke)

	// ===== Trash =====
	trash := v1.Group("/trash", authRequired)
	trash.Get("/", h.Trash.List)
	trash.Delete("/", h.Trash.EmptyTrash)
	trash.Post("/:id/restore", h.Trash.Restore)
	trash.Delete("/:id", h.Trash.PermanentDelete)

	// ===== Search =====
	v1.Get("/search", authRequired, h.Search.Search)

	// ===== Admin (require auth + admin role) =====
	// Pakai Use() dengan path prefix langsung di v1 untuk memastikan middleware chain
	v1.Use("/admin", authRequired, adminOnly)
	v1.Get("/admin/users", h.Admin.ListUsers)
	v1.Post("/admin/users", h.Admin.CreateUser)
	v1.Get("/admin/users/:id", h.Admin.GetUser)
	v1.Patch("/admin/users/:id", h.Admin.UpdateUser)
	v1.Post("/admin/users/:id/suspend", h.Admin.Suspend)
	v1.Post("/admin/users/:id/activate", h.Admin.Activate)
	v1.Patch("/admin/users/:id/quota", h.Admin.UpdateQuota)
	v1.Delete("/admin/users/:id", h.Admin.DeleteUser)
	v1.Post("/admin/users/:id/reset-password", h.Admin.ResetPassword)
	v1.Get("/admin/analytics", h.Admin.Analytics)
	v1.Get("/admin/activity-log", h.Admin.ActivityLog)
	v1.Get("/admin/settings", h.Admin.GetSettings)
	v1.Patch("/admin/settings", h.Admin.UpdateSettings)

	// 404 handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Endpoint not found",
			"error":   fiber.Map{"code": "NOT_FOUND"},
		})
	})
}
