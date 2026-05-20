package services

import (
	"context"
	"errors"
	"path"
	"strings"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/google/uuid"
)

type FolderService struct {
	folders *repositories.FolderRepository
	files   *repositories.FileRepository
}

func NewFolderService(folders *repositories.FolderRepository, files *repositories.FileRepository) *FolderService {
	return &FolderService{folders: folders, files: files}
}

// Create membuat folder baru. parentID nil = root.
func (s *FolderService) Create(ctx context.Context, userID uuid.UUID, name string, parentID *uuid.UUID) (*models.Folder, error) {
	name = strings.TrimSpace(utils.SanitizeFilename(name))
	if name == "" {
		return nil, apperrors.ErrBadRequest("folder name cannot be empty")
	}

	// Build path
	folderPath := "/" + name
	if parentID != nil {
		parent, err := s.folders.GetByID(ctx, userID, *parentID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "PARENT_NOT_FOUND", "Parent folder not found")
			}
			return nil, err
		}
		if parent.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot create folder inside deleted folder")
		}
		folderPath = parent.Path + "/" + name
	}

	folder := &models.Folder{
		UserID:   userID,
		ParentID: parentID,
		Name:     name,
		Path:     folderPath,
	}

	if err := s.folders.Create(ctx, folder); err != nil {
		var dup *repositories.ErrDuplicate
		if errors.As(err, &dup) {
			return nil, apperrors.New(409, "FOLDER_EXISTS", "A folder with this name already exists in the parent")
		}
		return nil, err
	}
	return folder, nil
}

// GetByID return folder dengan check ownership.
func (s *FolderService) GetByID(ctx context.Context, userID, folderID uuid.UUID) (*models.Folder, error) {
	folder, err := s.folders.GetByID(ctx, userID, folderID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return folder, nil
}

// GetContents return folder + subfolder + files (untuk endpoint browse folder).
type FolderContents struct {
	Folder     *models.Folder    // nil jika root
	Breadcrumb []models.Folder
	Subfolders []models.Folder
	Files      []models.File
	Total      int
}

func (s *FolderService) GetContents(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, sort, order string, limit, offset int) (*FolderContents, error) {
	res := &FolderContents{}

	if folderID != nil {
		folder, err := s.folders.GetByID(ctx, userID, *folderID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.ErrNotFound
			}
			return nil, err
		}
		if folder.IsDeleted() {
			return nil, apperrors.ErrNotFound
		}
		res.Folder = folder

		breadcrumb, err := s.folders.GetBreadcrumb(ctx, userID, *folderID)
		if err == nil {
			res.Breadcrumb = breadcrumb
		}
	}

	subfolders, err := s.folders.ListByParent(ctx, userID, folderID, false)
	if err != nil {
		return nil, err
	}
	res.Subfolders = subfolders

	files, total, err := s.files.ListByFolder(ctx, repositories.ListFilesParams{
		UserID:   userID,
		FolderID: folderID,
		Sort:     sort,
		Order:    order,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		return nil, err
	}
	res.Files = files
	res.Total = total
	return res, nil
}

// Rename rename folder. Update path-nya beserta semua descendant.
func (s *FolderService) Rename(ctx context.Context, userID, folderID uuid.UUID, newName string) (*models.Folder, error) {
	newName = strings.TrimSpace(utils.SanitizeFilename(newName))
	if newName == "" {
		return nil, apperrors.ErrBadRequest("name cannot be empty")
	}

	folder, err := s.folders.GetByID(ctx, userID, folderID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	if folder.IsDeleted() {
		return nil, apperrors.ErrNotFound
	}

	if folder.Name == newName {
		return folder, nil
	}

	// Build new path
	newPath := "/" + newName
	if folder.ParentID != nil {
		parent, err := s.folders.GetByID(ctx, userID, *folder.ParentID)
		if err != nil {
			return nil, err
		}
		newPath = parent.Path + "/" + newName
	}

	if err := s.folders.UpdateName(ctx, userID, folderID, newName, newPath); err != nil {
		var dup *repositories.ErrDuplicate
		if errors.As(err, &dup) {
			return nil, apperrors.New(409, "FOLDER_EXISTS", "A folder with this name already exists")
		}
		return nil, err
	}

	folder.Name = newName
	folder.Path = newPath
	return folder, nil
}

// Move pindah folder ke parent baru.
func (s *FolderService) Move(ctx context.Context, userID, folderID uuid.UUID, newParentID *uuid.UUID) (*models.Folder, error) {
	folder, err := s.folders.GetByID(ctx, userID, folderID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	if folder.IsDeleted() {
		return nil, apperrors.ErrNotFound
	}

	// Cek tidak pindah ke dirinya sendiri / descendant
	if newParentID != nil {
		if *newParentID == folderID {
			return nil, apperrors.ErrBadRequest("cannot move folder into itself")
		}
		isDesc, err := s.folders.IsDescendantOf(ctx, userID, folderID, *newParentID)
		if err != nil {
			return nil, err
		}
		if isDesc {
			return nil, apperrors.ErrBadRequest("cannot move folder into its descendant")
		}
	}

	// Build new path
	newPath := "/" + folder.Name
	if newParentID != nil {
		parent, err := s.folders.GetByID(ctx, userID, *newParentID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "PARENT_NOT_FOUND", "Target parent folder not found")
			}
			return nil, err
		}
		if parent.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot move into deleted folder")
		}
		newPath = parent.Path + "/" + folder.Name
	}

	if err := s.folders.UpdateParent(ctx, userID, folderID, newParentID, newPath); err != nil {
		var dup *repositories.ErrDuplicate
		if errors.As(err, &dup) {
			return nil, apperrors.New(409, "FOLDER_EXISTS", "A folder with this name already exists in target")
		}
		return nil, err
	}

	folder.ParentID = newParentID
	folder.Path = newPath
	return folder, nil
}

// Delete soft-delete folder beserta subfolder & file di dalamnya.
func (s *FolderService) Delete(ctx context.Context, userID, folderID uuid.UUID) error {
	if err := s.folders.SoftDelete(ctx, userID, folderID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

// =============================================================================
// Helpers
// =============================================================================

// joinPath safe join path (cegah double slash, trailing slash).
func joinPath(parent, name string) string {
	if parent == "" || parent == "/" {
		return "/" + name
	}
	return path.Join(parent, name)
}
