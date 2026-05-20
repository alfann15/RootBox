package handlers

import (
	"strconv"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type SearchHandler struct {
	search *services.SearchService
}

func NewSearchHandler(search *services.SearchService) *SearchHandler {
	return &SearchHandler{search: search}
}

// Search GET /search?q=...&type=...&date_from=...&date_to=...&size_min=...&size_max=...
func (h *SearchHandler) Search(c *fiber.Ctx) error {
	in := services.SearchInput{
		UserID:  middleware.GetUserID(c),
		Query:   c.Query("q"),
		Type:    c.Query("type"),
		Page:    atoi(c.Query("page", "1"), 1),
		PerPage: atoi(c.Query("per_page", "20"), 20),
	}

	if v := c.Query("folder_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		in.FolderID = &id
	}

	if v := c.Query("date_from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return apperrors.ErrBadRequest("date_from must be ISO 8601")
		}
		in.DateFrom = &t
	}
	if v := c.Query("date_to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return apperrors.ErrBadRequest("date_to must be ISO 8601")
		}
		in.DateTo = &t
	}

	if v := c.Query("size_min"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return apperrors.ErrBadRequest("invalid size_min")
		}
		in.SizeMin = &n
	}
	if v := c.Query("size_max"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return apperrors.ErrBadRequest("invalid size_max")
		}
		in.SizeMax = &n
	}

	files, total, err := h.search.Search(c.UserContext(), in)
	if err != nil {
		return err
	}

	out := make([]fiber.Map, 0, len(files))
	for i := range files {
		out = append(out, fileToMap(&files[i]))
	}
	return utils.Paginated(c, out, in.Page, in.PerPage, total)
}
