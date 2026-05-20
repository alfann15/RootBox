package services

import (
	"context"
	"errors"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/google/uuid"
)

const shareTokenLength = 24

type ShareService struct {
	cfg     *config.Config
	shares  *repositories.ShareRepository
	files   *repositories.FileRepository
	folders *repositories.FolderRepository
	users   *repositories.UserRepository
}

func NewShareService(
	cfg *config.Config,
	shares *repositories.ShareRepository,
	files *repositories.FileRepository,
	folders *repositories.FolderRepository,
	users *repositories.UserRepository,
) *ShareService {
	return &ShareService{cfg: cfg, shares: shares, files: files, folders: folders, users: users}
}

// =============================================================================
// Create
// =============================================================================

type CreateShareInput struct {
	UserID           uuid.UUID
	FileID           *uuid.UUID // either file or folder
	FolderID         *uuid.UUID
	IsPublic         bool
	Password         string
	ExpiresAt        *time.Time
	Permission       string
	SharedWithUserID *uuid.UUID
}

// Create membuat share link baru untuk file ATAU folder.
func (s *ShareService) Create(ctx context.Context, in CreateShareInput) (*models.Share, error) {
	// Validasi: harus salah satu dari file atau folder, tidak keduanya
	if (in.FileID == nil && in.FolderID == nil) || (in.FileID != nil && in.FolderID != nil) {
		return nil, apperrors.ErrBadRequest("must specify either file_id or folder_id")
	}

	// Validate ownership
	if in.FileID != nil {
		file, err := s.files.GetByID(ctx, in.UserID, *in.FileID, false)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "FILE_NOT_FOUND", "File not found")
			}
			return nil, err
		}
		if file.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot share deleted file")
		}
	}
	if in.FolderID != nil {
		folder, err := s.folders.GetByID(ctx, in.UserID, *in.FolderID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Folder not found")
			}
			return nil, err
		}
		if folder.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot share deleted folder")
		}
	}

	switch in.Permission {
	case "":
		in.Permission = models.PermissionView
	case models.PermissionView, models.PermissionDownload, models.PermissionEdit:
	default:
		return nil, apperrors.ErrBadRequest("invalid permission")
	}

	if !in.IsPublic && in.SharedWithUserID == nil {
		return nil, apperrors.ErrBadRequest("non-public share requires shared_with_user_id")
	}
	if in.IsPublic {
		in.SharedWithUserID = nil
	}

	if in.SharedWithUserID != nil {
		_, err := s.users.GetByID(ctx, *in.SharedWithUserID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "USER_NOT_FOUND", "Target user not found")
			}
			return nil, err
		}
	}

	token, err := utils.GenerateRandomToken(shareTokenLength)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate token")
	}

	var pwdHash *string
	if in.Password != "" {
		hash, err := utils.HashPassword(in.Password)
		if err != nil {
			return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
		}
		pwdHash = &hash
	}

	share := &models.Share{
		FileID:       in.FileID,
		FolderID:     in.FolderID,
		UserID:       in.UserID,
		SharedWithID: in.SharedWithUserID,
		Token:        token,
		PasswordHash: pwdHash,
		Permission:   in.Permission,
		IsPublic:     in.IsPublic,
		ExpiresAt:    in.ExpiresAt,
	}
	if err := s.shares.Create(ctx, share); err != nil {
		return nil, err
	}
	return share, nil
}

// =============================================================================
// List, Update, Revoke
// =============================================================================

func (s *ShareService) List(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.Share, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.shares.ListByUser(ctx, userID, perPage, (page-1)*perPage)
}

type UpdateShareInput struct {
	UserID     uuid.UUID
	ShareID    uuid.UUID
	ExpiresAt  *time.Time
	Password   *string
	Permission *string
}

func (s *ShareService) Update(ctx context.Context, in UpdateShareInput) error {
	var pwdHash *string
	if in.Password != nil {
		if *in.Password == "" {
			empty := ""
			pwdHash = &empty
		} else {
			hash, err := utils.HashPassword(*in.Password)
			if err != nil {
				return apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
			}
			pwdHash = &hash
		}
	}
	if err := s.shares.Update(ctx, in.UserID, in.ShareID, in.ExpiresAt, pwdHash, in.Permission); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

func (s *ShareService) Revoke(ctx context.Context, userID, shareID uuid.UUID) error {
	if err := s.shares.Revoke(ctx, userID, shareID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

// =============================================================================
// Public Access
// =============================================================================

// PublicShareInfo info yang return ke recipient.
type PublicShareInfo struct {
	Share  *models.Share
	File   *models.File   // nil kalau folder share
	Folder *models.Folder // nil kalau file share
	Owner  *models.User
}

// AccessByToken validasi token dan return info share.
// Untuk folder share, tidak return contents (pakai ListSharedFolderContents).
func (s *ShareService) AccessByToken(ctx context.Context, token, password string) (*PublicShareInfo, error) {
	share, err := s.shares.GetByToken(ctx, token)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if share.IsRevoked() {
		return nil, apperrors.New(410, "SHARE_REVOKED", "Share link has been revoked")
	}
	if share.IsExpired() {
		return nil, apperrors.New(410, "SHARE_EXPIRED", "Share link has expired")
	}

	if share.HasPassword() {
		if password == "" {
			return nil, apperrors.New(401, "PASSWORD_REQUIRED", "Password required")
		}
		if !utils.VerifyPassword(*share.PasswordHash, password) {
			return nil, apperrors.New(401, "INVALID_PASSWORD", "Invalid password")
		}
	}

	info := &PublicShareInfo{Share: share}

	if share.IsFile() {
		file, err := s.files.GetByID(ctx, share.UserID, *share.FileID, false)
		if err != nil {
			return nil, apperrors.New(404, "FILE_NOT_FOUND", "Shared file no longer exists")
		}
		info.File = file
	}
	if share.IsFolder() {
		folder, err := s.folders.GetByID(ctx, share.UserID, *share.FolderID)
		if err != nil {
			return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Shared folder no longer exists")
		}
		if folder.IsDeleted() {
			return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Shared folder no longer exists")
		}
		info.Folder = folder
	}

	owner, err := s.users.GetByID(ctx, share.UserID)
	if err != nil {
		return nil, err
	}
	info.Owner = owner

	_ = s.shares.IncrementView(ctx, share.ID)

	return info, nil
}

// AccessForDownload validate share & return file untuk download.
// File harus berada di share scope (file share atau dalam folder share).
func (s *ShareService) AccessForDownload(ctx context.Context, token, password string, fileID *uuid.UUID) (*models.File, error) {
	info, err := s.AccessByToken(ctx, token, password)
	if err != nil {
		return nil, err
	}

	if info.Share.Permission != models.PermissionDownload && info.Share.Permission != models.PermissionEdit {
		return nil, apperrors.New(403, "FORBIDDEN", "Download not allowed for this share")
	}

	target, err := s.resolveSharedFile(ctx, info, fileID)
	if err != nil {
		return nil, err
	}

	_ = s.shares.IncrementDownload(ctx, info.Share.ID)
	return target, nil
}

// AccessForPreview validate share & return file untuk inline preview.
// fileID required kalau folder share, optional kalau file share.
func (s *ShareService) AccessForPreview(ctx context.Context, token, password string, fileID *uuid.UUID) (*models.File, error) {
	info, err := s.AccessByToken(ctx, token, password)
	if err != nil {
		return nil, err
	}
	return s.resolveSharedFile(ctx, info, fileID)
}

// resolveSharedFile cari file yang dimaksud:
// - File share: fileID di-ignore, return file dari share
// - Folder share: fileID required, file harus berada di dalam folder (or descendants)
func (s *ShareService) resolveSharedFile(ctx context.Context, info *PublicShareInfo, fileID *uuid.UUID) (*models.File, error) {
	if info.Share.IsFile() {
		return info.File, nil
	}

	// Folder share — fileID wajib
	if fileID == nil {
		return nil, apperrors.ErrBadRequest("file_id is required for folder share")
	}

	file, err := s.files.GetByID(ctx, info.Share.UserID, *fileID, false)
	if err != nil {
		return nil, apperrors.New(404, "FILE_NOT_FOUND", "File not found in shared folder")
	}
	if file.IsDeleted() {
		return nil, apperrors.New(404, "FILE_NOT_FOUND", "File no longer available")
	}

	// Pastikan file ada dalam scope folder yg di-share (folder atau descendant-nya)
	if !s.isFileInFolderScope(ctx, file, info.Folder) {
		return nil, apperrors.New(403, "FORBIDDEN", "File is not part of the shared folder")
	}

	return file, nil
}

// isFileInFolderScope cek apakah file ada di folder atau descendant-nya.
func (s *ShareService) isFileInFolderScope(ctx context.Context, file *models.File, scope *models.Folder) bool {
	if file.FolderID == nil {
		return false
	}
	if *file.FolderID == scope.ID {
		return true
	}
	// Cek descendant: get folder file, lalu check path-nya
	folder, err := s.folders.GetByID(ctx, file.UserID, *file.FolderID)
	if err != nil {
		return false
	}
	// Path scope: "/Documents", path file folder: "/Documents/Work"
	scopePrefix := scope.Path + "/"
	return folder.Path == scope.Path || (len(folder.Path) > len(scope.Path) && folder.Path[:len(scopePrefix)] == scopePrefix)
}

// ListSharedFolderContents return folder contents dalam scope share.
// targetFolderID optional - kalau nil, return root share folder. Kalau diisi, harus dalam scope.
func (s *ShareService) ListSharedFolderContents(ctx context.Context, token, password string, targetFolderID *uuid.UUID) (*FolderContents, *models.Folder, error) {
	info, err := s.AccessByToken(ctx, token, password)
	if err != nil {
		return nil, nil, err
	}
	if !info.Share.IsFolder() {
		return nil, nil, apperrors.New(400, "NOT_FOLDER_SHARE", "This is not a folder share")
	}

	// Default: list root share folder
	folderToList := info.Folder

	// Kalau ada targetFolderID, validasi harus dalam scope
	if targetFolderID != nil && *targetFolderID != info.Folder.ID {
		target, err := s.folders.GetByID(ctx, info.Share.UserID, *targetFolderID)
		if err != nil {
			return nil, nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Folder not found")
		}
		if target.IsDeleted() {
			return nil, nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Folder not found")
		}
		// Check apakah target adalah descendant dari shared folder
		if target.ID != info.Folder.ID {
			scopePrefix := info.Folder.Path + "/"
			if len(target.Path) <= len(info.Folder.Path) || target.Path[:len(scopePrefix)] != scopePrefix {
				return nil, nil, apperrors.New(403, "FORBIDDEN", "Folder is outside shared scope")
			}
		}
		folderToList = target
	}

	// Get contents
	subfolders, err := s.folders.ListByParent(ctx, info.Share.UserID, &folderToList.ID, false)
	if err != nil {
		return nil, nil, err
	}
	files, total, err := s.files.ListByFolder(ctx, repositories.ListFilesParams{
		UserID:   info.Share.UserID,
		FolderID: &folderToList.ID,
		Sort:     "name",
		Order:    "asc",
		Limit:    100,
		Offset:   0,
	})
	if err != nil {
		return nil, nil, err
	}

	return &FolderContents{
		Folder:     folderToList,
		Subfolders: subfolders,
		Files:      files,
		Total:      total,
	}, info.Folder, nil
}
