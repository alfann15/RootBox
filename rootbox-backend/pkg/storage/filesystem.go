package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var (
	// ErrPathTraversal dikembalikan jika path mencoba keluar dari root.
	ErrPathTraversal = errors.New("path traversal detected")
	// ErrNotFound dikembalikan jika file tidak ditemukan.
	ErrNotFound = errors.New("file not found")
)

// Storage adalah abstraction untuk operasi file di filesystem.
// Semua path yang masuk/keluar adalah RELATIVE terhadap root.
type Storage struct {
	root string // absolute path
}

// New membuat storage baru. root adalah path direktori utama
// (misal "./storage" atau "/var/rootbox/storage").
func New(root string) (*Storage, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve abs path: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("create root dir: %w", err)
	}
	return &Storage{root: abs}, nil
}

// Root return absolute root path.
func (s *Storage) Root() string {
	return s.root
}

// resolvePath join root dengan relative path, validasi tidak keluar root.
func (s *Storage) resolvePath(relPath string) (string, error) {
	if relPath == "" {
		return "", errors.New("empty path")
	}

	// Bersihkan path (handle .., //, dll)
	cleaned := filepath.Clean(relPath)
	if strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return "", ErrPathTraversal
	}

	full := filepath.Join(s.root, cleaned)

	// Double check: hasil harus tetap di dalam root
	rel, err := filepath.Rel(s.root, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", ErrPathTraversal
	}

	return full, nil
}

// UserDir return relative path direktori user.
// Contoh: "users/{userID}".
func UserDir(userID uuid.UUID) string {
	return filepath.ToSlash(filepath.Join("users", userID.String()))
}

// UserFilesDir return path direktori file user.
func UserFilesDir(userID uuid.UUID) string {
	return filepath.ToSlash(filepath.Join("users", userID.String(), "files"))
}

// UserThumbDir return path direktori thumbnail user.
func UserThumbDir(userID uuid.UUID) string {
	return filepath.ToSlash(filepath.Join("users", userID.String(), "thumbnails"))
}

// UserTempDir return path direktori temporary user.
func UserTempDir(userID uuid.UUID) string {
	return filepath.ToSlash(filepath.Join("users", userID.String(), "temp"))
}

// GenerateStoragePath generate unique relative path untuk file baru.
// Format: users/{userID}/files/{uuid}{ext}
func GenerateStoragePath(userID uuid.UUID, ext string) string {
	id := uuid.New()
	return filepath.ToSlash(filepath.Join(UserFilesDir(userID), id.String()+ext))
}

// EnsureDir buat direktori jika belum ada (recursive).
// dirRelPath adalah relative terhadap root.
func (s *Storage) EnsureDir(dirRelPath string) error {
	full, err := s.resolvePath(dirRelPath)
	if err != nil {
		return err
	}
	return os.MkdirAll(full, 0o755)
}

// Save tulis content dari reader ke relPath. Buat direktori jika belum ada.
// Return jumlah bytes yang ditulis.
func (s *Storage) Save(relPath string, r io.Reader) (int64, error) {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return 0, fmt.Errorf("create dir: %w", err)
	}

	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, r)
	if err != nil {
		os.Remove(full) // cleanup partial
		return 0, fmt.Errorf("write file: %w", err)
	}
	return n, nil
}

// SaveFromPath copy file dari src ke relPath di storage.
// Lebih cepat dari Save(reader) untuk file besar (pakai os.Rename jika same disk).
func (s *Storage) SaveFromPath(relPath, srcPath string) (int64, error) {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return 0, err
	}

	// Try rename (fastest if same filesystem)
	if err := os.Rename(srcPath, full); err == nil {
		info, _ := os.Stat(full)
		if info != nil {
			return info.Size(), nil
		}
		return 0, nil
	}

	// Fallback: copy
	src, err := os.Open(srcPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()

	dst, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	defer dst.Close()

	n, err := io.Copy(dst, src)
	if err != nil {
		os.Remove(full)
		return 0, err
	}
	return n, nil
}

// Open buka file untuk read.
func (s *Storage) Open(relPath string) (*os.File, error) {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return f, nil
}

// AbsPath return absolute path untuk relPath (dipakai utk file streaming Fiber).
func (s *Storage) AbsPath(relPath string) (string, error) {
	return s.resolvePath(relPath)
}

// Stat return file info.
func (s *Storage) Stat(relPath string) (os.FileInfo, error) {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return info, nil
}

// Delete hapus file.
func (s *Storage) Delete(relPath string) error {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil {
		if os.IsNotExist(err) {
			return nil // idempotent
		}
		return err
	}
	return nil
}

// Copy copy file dari relSrc ke relDst.
func (s *Storage) Copy(relSrc, relDst string) (int64, error) {
	srcFull, err := s.resolvePath(relSrc)
	if err != nil {
		return 0, err
	}
	dstFull, err := s.resolvePath(relDst)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(dstFull), 0o755); err != nil {
		return 0, err
	}

	src, err := os.Open(srcFull)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	defer src.Close()

	dst, err := os.OpenFile(dstFull, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	defer dst.Close()

	return io.Copy(dst, src)
}

// AppendChunk append data ke file di relPath (untuk chunked upload).
// File akan dibuat jika belum ada.
func (s *Storage) AppendChunk(relPath string, r io.Reader) (int64, error) {
	full, err := s.resolvePath(relPath)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(f, r)
}
