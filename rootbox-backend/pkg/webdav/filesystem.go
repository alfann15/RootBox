package webdav

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
	"golang.org/x/net/webdav"
)

// FileSystem implements webdav.FileSystem yang dipetakan ke RootBox storage user.
// Setiap user punya scope filesystem sendiri (root = /storage/users/{userId}).
type FileSystem struct {
	userID  uuid.UUID
	storage *storage.Storage
	files   *repositories.FileRepository
	folders *repositories.FolderRepository
}

// NewFileSystem buat WebDAV filesystem untuk user tertentu.
func NewFileSystem(
	userID uuid.UUID,
	st *storage.Storage,
	files *repositories.FileRepository,
	folders *repositories.FolderRepository,
) *FileSystem {
	return &FileSystem{
		userID:  userID,
		storage: st,
		files:   files,
		folders: folders,
	}
}

// Mkdir create folder dengan path tertentu (path WebDAV dari root user).
func (fs *FileSystem) Mkdir(ctx context.Context, name string, perm os.FileMode) error {
	cleanPath := cleanPath(name)
	if cleanPath == "/" {
		return os.ErrExist
	}

	// Cari parent folder
	parentPath, folderName := pathpkg.Split(cleanPath)
	parentPath = strings.TrimSuffix(parentPath, "/")

	parentID, err := fs.resolveFolderID(ctx, parentPath)
	if err != nil {
		return err
	}

	// Cek apakah sudah ada folder dengan nama tsb
	exists, err := fs.folders.ExistsByNameInParent(ctx, fs.userID, parentID, folderName)
	if err != nil {
		return err
	}
	if exists {
		return os.ErrExist
	}

	// Build path
	folderPath := "/" + folderName
	if parentID != nil {
		parent, err := fs.folders.GetByID(ctx, fs.userID, *parentID)
		if err != nil {
			return err
		}
		folderPath = parent.Path + "/" + folderName
	}

	folder := &models.Folder{
		UserID:   fs.userID,
		ParentID: parentID,
		Name:     folderName,
		Path:     folderPath,
	}
	return fs.folders.Create(ctx, folder)
}

// OpenFile open file untuk read/write/create.
func (fs *FileSystem) OpenFile(ctx context.Context, name string, flag int, perm os.FileMode) (webdav.File, error) {
	cleanPath := cleanPath(name)

	// Root path special case
	if cleanPath == "/" {
		return &davDir{
			fs:       fs,
			ctx:      ctx,
			path:     "/",
			folderID: nil,
		}, nil
	}

	// Cek apakah ini file atau folder
	parentPath, baseName := pathpkg.Split(cleanPath)
	parentPath = strings.TrimSuffix(parentPath, "/")
	parentID, err := fs.resolveFolderID(ctx, parentPath)
	if err != nil {
		// Parent doesn't exist, kalau mode CREATE, error
		if flag&os.O_CREATE != 0 {
			return nil, os.ErrNotExist
		}
		return nil, err
	}

	// Cek apakah path ini folder
	folder, _ := fs.findFolderByName(ctx, parentID, baseName)
	if folder != nil {
		return &davDir{
			fs:       fs,
			ctx:      ctx,
			path:     cleanPath,
			folderID: &folder.ID,
		}, nil
	}

	// Cek apakah file
	file, _ := fs.findFileByName(ctx, parentID, baseName)
	if file != nil {
		// Open existing file
		if flag&os.O_TRUNC != 0 || flag&os.O_WRONLY != 0 {
			// Replace existing file
			return fs.openFileForWrite(ctx, parentID, baseName, file)
		}
		return fs.openFileForRead(ctx, file)
	}

	// File doesn't exist
	if flag&os.O_CREATE != 0 {
		// Create new
		return fs.openFileForWrite(ctx, parentID, baseName, nil)
	}

	return nil, os.ErrNotExist
}

// RemoveAll delete file atau folder.
func (fs *FileSystem) RemoveAll(ctx context.Context, name string) error {
	cleanPath := cleanPath(name)
	if cleanPath == "/" {
		return errors.New("cannot remove root")
	}

	parentPath, baseName := pathpkg.Split(cleanPath)
	parentPath = strings.TrimSuffix(parentPath, "/")
	parentID, err := fs.resolveFolderID(ctx, parentPath)
	if err != nil {
		return err
	}

	// Try folder first
	folder, _ := fs.findFolderByName(ctx, parentID, baseName)
	if folder != nil {
		return fs.folders.SoftDelete(ctx, fs.userID, folder.ID)
	}

	// Then file
	file, _ := fs.findFileByName(ctx, parentID, baseName)
	if file != nil {
		return fs.files.SoftDelete(ctx, fs.userID, file.ID)
	}

	return os.ErrNotExist
}

// Rename move/rename file atau folder.
func (fs *FileSystem) Rename(ctx context.Context, oldName, newName string) error {
	oldClean := cleanPath(oldName)
	newClean := cleanPath(newName)

	oldParentPath, oldBase := pathpkg.Split(oldClean)
	oldParentPath = strings.TrimSuffix(oldParentPath, "/")
	newParentPath, newBase := pathpkg.Split(newClean)
	newParentPath = strings.TrimSuffix(newParentPath, "/")

	oldParentID, err := fs.resolveFolderID(ctx, oldParentPath)
	if err != nil {
		return err
	}
	newParentID, err := fs.resolveFolderID(ctx, newParentPath)
	if err != nil {
		return err
	}

	// Try folder
	folder, _ := fs.findFolderByName(ctx, oldParentID, oldBase)
	if folder != nil {
		// Rename or move
		if oldParentID == newParentID || (oldParentID != nil && newParentID != nil && *oldParentID == *newParentID) {
			// Same parent: just rename
			newPath := "/" + newBase
			if newParentID != nil {
				parent, _ := fs.folders.GetByID(ctx, fs.userID, *newParentID)
				if parent != nil {
					newPath = parent.Path + "/" + newBase
				}
			}
			return fs.folders.UpdateName(ctx, fs.userID, folder.ID, newBase, newPath)
		}
		// Different parent: move
		newPath := "/" + folder.Name
		if newParentID != nil {
			parent, _ := fs.folders.GetByID(ctx, fs.userID, *newParentID)
			if parent != nil {
				newPath = parent.Path + "/" + folder.Name
			}
		}
		return fs.folders.UpdateParent(ctx, fs.userID, folder.ID, newParentID, newPath)
	}

	// Try file
	file, _ := fs.findFileByName(ctx, oldParentID, oldBase)
	if file != nil {
		if oldBase != newBase {
			if err := fs.files.UpdateName(ctx, fs.userID, file.ID, newBase); err != nil {
				return err
			}
		}
		// Move kalau parent berbeda
		samePARent := (oldParentID == nil && newParentID == nil) ||
			(oldParentID != nil && newParentID != nil && *oldParentID == *newParentID)
		if !samePARent {
			return fs.files.UpdateFolder(ctx, fs.userID, file.ID, newParentID)
		}
		return nil
	}

	return os.ErrNotExist
}

// Stat return info file/folder.
func (fs *FileSystem) Stat(ctx context.Context, name string) (os.FileInfo, error) {
	cleanPath := cleanPath(name)
	if cleanPath == "/" {
		return &davInfo{name: "/", isDir: true, modTime: time.Now()}, nil
	}

	parentPath, baseName := pathpkg.Split(cleanPath)
	parentPath = strings.TrimSuffix(parentPath, "/")
	parentID, err := fs.resolveFolderID(ctx, parentPath)
	if err != nil {
		return nil, err
	}

	folder, _ := fs.findFolderByName(ctx, parentID, baseName)
	if folder != nil {
		return &davInfo{
			name:    folder.Name,
			isDir:   true,
			modTime: folder.UpdatedAt,
		}, nil
	}

	file, _ := fs.findFileByName(ctx, parentID, baseName)
	if file != nil {
		return &davInfo{
			name:    file.Filename,
			size:    file.Size,
			modTime: file.UpdatedAt,
		}, nil
	}

	return nil, os.ErrNotExist
}

// =============================================================================
// Helpers
// =============================================================================

// cleanPath bersihkan path.
func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	cleaned := pathpkg.Clean("/" + strings.TrimPrefix(p, "/"))
	return cleaned
}

// resolveFolderID resolve path ke folder ID. Return nil untuk root.
func (fs *FileSystem) resolveFolderID(ctx context.Context, path string) (*uuid.UUID, error) {
	path = cleanPath(path)
	if path == "/" || path == "" {
		return nil, nil
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	var currentID *uuid.UUID

	for _, part := range parts {
		if part == "" {
			continue
		}
		folder, err := fs.findFolderByName(ctx, currentID, part)
		if err != nil || folder == nil {
			return nil, os.ErrNotExist
		}
		currentID = &folder.ID
	}
	return currentID, nil
}

// findFolderByName cari folder by name di parent.
func (fs *FileSystem) findFolderByName(ctx context.Context, parentID *uuid.UUID, name string) (*models.Folder, error) {
	folders, err := fs.folders.ListByParent(ctx, fs.userID, parentID, false)
	if err != nil {
		return nil, err
	}
	for i := range folders {
		if folders[i].Name == name {
			return &folders[i], nil
		}
	}
	return nil, nil
}

// findFileByName cari file by name di folder.
func (fs *FileSystem) findFileByName(ctx context.Context, folderID *uuid.UUID, name string) (*models.File, error) {
	files, _, err := fs.files.ListByFolder(ctx, repositories.ListFilesParams{
		UserID:   fs.userID,
		FolderID: folderID,
		Limit:    1000,
		Offset:   0,
	})
	if err != nil {
		return nil, err
	}
	for i := range files {
		if files[i].Filename == name {
			return &files[i], nil
		}
	}
	return nil, nil
}

// openFileForRead buka file untuk membaca.
func (fs *FileSystem) openFileForRead(_ context.Context, file *models.File) (webdav.File, error) {
	f, err := fs.storage.Open(file.StoragePath)
	if err != nil {
		return nil, err
	}
	return &davFile{
		fs:       fs,
		file:     f,
		dbFile:   file,
		readOnly: true,
	}, nil
}

// openFileForWrite buka file untuk write (create atau replace).
func (fs *FileSystem) openFileForWrite(ctx context.Context, parentID *uuid.UUID, name string, existing *models.File) (webdav.File, error) {
	// Tulis ke temp file dulu, finalize saat Close()
	tempID := uuid.New()
	tempPath := filepath.ToSlash(filepath.Join(
		"users", fs.userID.String(), "temp", "dav-"+tempID.String(),
	))
	absTemp, err := fs.storage.AbsPath(tempPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absTemp), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(absTemp, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}

	return &davFile{
		fs:       fs,
		file:     f,
		writing:  true,
		parentID: parentID,
		filename: name,
		existing: existing,
		tempPath: tempPath,
		absTemp:  absTemp,
		ctx:      ctx,
	}, nil
}

// =============================================================================
// davInfo implements os.FileInfo
// =============================================================================

type davInfo struct {
	name    string
	size    int64
	isDir   bool
	modTime time.Time
}

func (i *davInfo) Name() string       { return i.name }
func (i *davInfo) Size() int64        { return i.size }
func (i *davInfo) Mode() os.FileMode  { if i.isDir { return os.ModeDir | 0o755 }; return 0o644 }
func (i *davInfo) ModTime() time.Time { return i.modTime }
func (i *davInfo) IsDir() bool        { return i.isDir }
func (i *davInfo) Sys() any           { return nil }

// =============================================================================
// davDir implements webdav.File untuk directory listing
// =============================================================================

type davDir struct {
	fs       *FileSystem
	ctx      context.Context
	path     string
	folderID *uuid.UUID
	children []os.FileInfo
	pos      int
}

func (d *davDir) Read([]byte) (int, error)  { return 0, errors.New("is directory") }
func (d *davDir) Write([]byte) (int, error) { return 0, errors.New("is directory") }
func (d *davDir) Close() error              { return nil }
func (d *davDir) Seek(int64, int) (int64, error) {
	return 0, errors.New("is directory")
}

func (d *davDir) Stat() (os.FileInfo, error) {
	return &davInfo{name: pathpkg.Base(d.path), isDir: true, modTime: time.Now()}, nil
}

func (d *davDir) Readdir(count int) ([]os.FileInfo, error) {
	if d.children == nil {
		// Load children
		folders, err := d.fs.folders.ListByParent(d.ctx, d.fs.userID, d.folderID, false)
		if err != nil {
			return nil, err
		}
		files, _, err := d.fs.files.ListByFolder(d.ctx, repositories.ListFilesParams{
			UserID:   d.fs.userID,
			FolderID: d.folderID,
			Limit:    10000,
			Offset:   0,
		})
		if err != nil {
			return nil, err
		}

		out := make([]os.FileInfo, 0, len(folders)+len(files))
		for i := range folders {
			out = append(out, &davInfo{
				name:    folders[i].Name,
				isDir:   true,
				modTime: folders[i].UpdatedAt,
			})
		}
		for i := range files {
			out = append(out, &davInfo{
				name:    files[i].Filename,
				size:    files[i].Size,
				modTime: files[i].UpdatedAt,
			})
		}
		d.children = out
	}

	if count <= 0 {
		// Return all remaining
		result := d.children[d.pos:]
		d.pos = len(d.children)
		return result, nil
	}

	if d.pos >= len(d.children) {
		return nil, io.EOF
	}

	end := d.pos + count
	if end > len(d.children) {
		end = len(d.children)
	}
	result := d.children[d.pos:end]
	d.pos = end
	return result, nil
}

// =============================================================================
// davFile implements webdav.File
// =============================================================================

type davFile struct {
	fs       *FileSystem
	file     *os.File
	dbFile   *models.File
	readOnly bool

	// Untuk write:
	writing  bool
	parentID *uuid.UUID
	filename string
	existing *models.File
	tempPath string
	absTemp  string
	ctx      context.Context
}

func (f *davFile) Read(p []byte) (int, error)  { return f.file.Read(p) }
func (f *davFile) Write(p []byte) (int, error) { return f.file.Write(p) }

func (f *davFile) Seek(offset int64, whence int) (int64, error) {
	return f.file.Seek(offset, whence)
}

func (f *davFile) Close() error {
	if err := f.file.Close(); err != nil {
		return err
	}
	if !f.writing {
		return nil
	}

	// Finalize: move temp to permanent storage & insert/update DB record
	defer os.Remove(f.absTemp) // cleanup if anything fails

	info, err := os.Stat(f.absTemp)
	if err != nil {
		return err
	}

	// Detect MIME
	tempReader, err := os.Open(f.absTemp)
	if err != nil {
		return err
	}
	mime, _, err := utils.DetectMimeFromReader(tempReader)
	tempReader.Close()
	if err != nil {
		mime = "application/octet-stream"
	}

	// Calculate checksum
	checksum, err := utils.CalculateChecksumFile(f.absTemp)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(f.filename))
	finalRel := storage.GenerateStoragePath(f.fs.userID, ext)
	if _, err := f.fs.storage.SaveFromPath(finalRel, f.absTemp); err != nil {
		return err
	}

	// Insert OR update DB
	if f.existing != nil {
		// Replace: update existing record's storage_path & checksum
		// Hapus storage lama
		_ = f.fs.storage.Delete(f.existing.StoragePath)
		// Update via raw query (workaround karena gak ada UpdateAll method)
		// Simplified: hapus lama, insert baru
		_, _, _, _ = f.fs.files.PermanentDelete(f.ctx, f.fs.userID, f.existing.ID)
	}

	dbFile := &models.File{
		UserID:       f.fs.userID,
		FolderID:     f.parentID,
		Filename:     f.filename,
		OriginalName: f.filename,
		Size:         info.Size(),
		MimeType:     mime,
		Extension:    optionalString(ext),
		Checksum:     checksum,
		StoragePath:  finalRel,
	}
	if err := f.fs.files.Create(f.ctx, dbFile); err != nil {
		_ = f.fs.storage.Delete(finalRel)
		return err
	}
	return nil
}

func (f *davFile) Stat() (os.FileInfo, error) {
	if f.dbFile != nil {
		return &davInfo{
			name:    f.dbFile.Filename,
			size:    f.dbFile.Size,
			modTime: f.dbFile.UpdatedAt,
		}, nil
	}
	return f.file.Stat()
}

func (f *davFile) Readdir(int) ([]os.FileInfo, error) {
	return nil, errors.New("not a directory")
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// suppress unused import warning
var _ = fmt.Sprintf
