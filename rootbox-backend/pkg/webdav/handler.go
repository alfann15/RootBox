package webdav

import (
	"net/http"
	"strings"
	"sync"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"go.uber.org/zap"
	"golang.org/x/net/webdav"
)

// Handler bridge dari Fiber ke golang.org/x/net/webdav.Handler.
type Handler struct {
	users      *repositories.UserRepository
	files      *repositories.FileRepository
	folders    *repositories.FolderRepository
	storage    *storage.Storage
	lockSystem webdav.LockSystem
	mu         sync.RWMutex
	handlers   map[string]*webdav.Handler // cache per user
}

// NewHandler buat WebDAV handler.
func NewHandler(
	users *repositories.UserRepository,
	files *repositories.FileRepository,
	folders *repositories.FolderRepository,
	st *storage.Storage,
) *Handler {
	return &Handler{
		users:      users,
		files:      files,
		folders:    folders,
		storage:    st,
		lockSystem: webdav.NewMemLS(),
		handlers:   make(map[string]*webdav.Handler),
	}
}

// Serve handler untuk Fiber. Authenticate via Basic Auth, lalu delegate ke webdav.Handler.
func (h *Handler) Serve(c *fiber.Ctx) error {
	// Parse Basic Auth
	auth := c.Get("Authorization")
	if !strings.HasPrefix(auth, "Basic ") {
		c.Set("WWW-Authenticate", `Basic realm="RootBox WebDAV"`)
		return c.Status(401).SendString("Unauthorized")
	}

	username, password, ok := parseBasicAuth(auth)
	if !ok {
		c.Set("WWW-Authenticate", `Basic realm="RootBox WebDAV"`)
		return c.Status(401).SendString("Invalid credentials")
	}

	// Verify credentials
	user, err := h.users.GetByIdentifier(c.UserContext(), username)
	if err != nil {
		c.Set("WWW-Authenticate", `Basic realm="RootBox WebDAV"`)
		return c.Status(401).SendString("Invalid credentials")
	}
	if user.Status != models.StatusActive {
		return c.Status(403).SendString("Account not active")
	}
	if !utils.VerifyPassword(user.PasswordHash, password) {
		c.Set("WWW-Authenticate", `Basic realm="RootBox WebDAV"`)
		return c.Status(401).SendString("Invalid credentials")
	}

	// Get atau create webdav.Handler untuk user ini
	davHandler := h.getOrCreateHandler(user.ID.String())

	// Setup filesystem untuk request ini
	fs := NewFileSystem(user.ID, h.storage, h.files, h.folders)
	davHandler.FileSystem = fs

	// Adapt fiber.Ctx ke http.Handler
	return adaptor.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip /webdav prefix dari URL.Path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/webdav")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		davHandler.ServeHTTP(w, r)
	}))(c)
}

func (h *Handler) getOrCreateHandler(userID string) *webdav.Handler {
	h.mu.RLock()
	if dh, ok := h.handlers[userID]; ok {
		h.mu.RUnlock()
		return dh
	}
	h.mu.RUnlock()

	h.mu.Lock()
	defer h.mu.Unlock()
	if dh, ok := h.handlers[userID]; ok {
		return dh
	}

	dh := &webdav.Handler{
		Prefix:     "/webdav",
		LockSystem: h.lockSystem,
		Logger: func(r *http.Request, err error) {
			if err != nil {
				utils.Logger().Debug("webdav request",
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.Error(err),
				)
			}
		},
	}
	h.handlers[userID] = dh
	return dh
}

// parseBasicAuth parse "Basic base64(user:pass)"
func parseBasicAuth(auth string) (username, password string, ok bool) {
	const prefix = "Basic "
	if !strings.HasPrefix(auth, prefix) {
		return "", "", false
	}
	encoded := auth[len(prefix):]
	decoded, err := base64Decode(encoded)
	if err != nil {
		return "", "", false
	}
	idx := strings.IndexByte(decoded, ':')
	if idx < 0 {
		return "", "", false
	}
	return decoded[:idx], decoded[idx+1:], true
}

func base64Decode(s string) (string, error) {
	data, err := stdBase64Decode(s)
	return string(data), err
}
