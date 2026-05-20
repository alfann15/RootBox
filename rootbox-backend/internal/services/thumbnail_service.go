package services

import (
	"bytes"
	"context"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/image/draw"

	// Register decoders
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// Thumbnail size constants
const (
	ThumbSizeSmall  = 128
	ThumbSizeMedium = 256
	ThumbSizeLarge  = 512
)

// ThumbnailService handle generate thumbnail untuk image.
type ThumbnailService struct {
	storage *storage.Storage
	files   *repositories.FileRepository
}

func NewThumbnailService(s *storage.Storage, files *repositories.FileRepository) *ThumbnailService {
	return &ThumbnailService{storage: s, files: files}
}

// GenerateForFile generate thumbnail (large 512px) untuk file image dengan high-quality resize.
// Untuk video, extract frame via ffmpeg lalu resize.
// Return path thumbnail (relative).
func (ts *ThumbnailService) GenerateForFile(ctx context.Context, file *models.File) (string, error) {
	switch {
	case utils.IsImageMime(file.MimeType):
		return ts.generateImageThumbnail(ctx, file)
	case utils.IsVideoMime(file.MimeType):
		return ts.generateVideoThumbnail(ctx, file)
	}
	return "", nil
}

// generateImageThumbnail handle image files.
func (ts *ThumbnailService) generateImageThumbnail(ctx context.Context, file *models.File) (string, error) {
	srcFile, err := ts.storage.Open(file.StoragePath)
	if err != nil {
		return "", err
	}
	defer srcFile.Close()

	img, format, err := image.Decode(srcFile)
	if err != nil {
		utils.Logger().Warn("thumbnail decode failed",
			zap.String("file_id", file.ID.String()),
			zap.String("mime", file.MimeType),
			zap.Error(err))
		return "", nil
	}

	thumb := resizeKeepAspect(img, ThumbSizeLarge)

	var buf bytes.Buffer
	switch strings.ToLower(format) {
	case "png":
		if err := png.Encode(&buf, thumb); err != nil {
			return "", err
		}
	case "gif":
		if err := gif.Encode(&buf, thumb, nil); err != nil {
			return "", err
		}
	default:
		if err := jpeg.Encode(&buf, thumb, &jpeg.Options{Quality: 90}); err != nil {
			return "", err
		}
	}

	thumbExt := ".jpg"
	switch strings.ToLower(format) {
	case "png":
		thumbExt = ".png"
	case "gif":
		thumbExt = ".gif"
	}

	thumbID := uuid.New()
	thumbRelPath := filepath.ToSlash(filepath.Join(
		storage.UserThumbDir(file.UserID),
		thumbID.String()+thumbExt,
	))

	if _, err := ts.storage.Save(thumbRelPath, &buf); err != nil {
		return "", err
	}

	if err := ts.files.UpdateThumbnail(ctx, file.ID, thumbRelPath); err != nil {
		_ = ts.storage.Delete(thumbRelPath)
		return "", err
	}

	return thumbRelPath, nil
}

// generateVideoThumbnail extract frame dari video pakai ffmpeg, lalu resize.
// Return "" tanpa error kalau ffmpeg tidak available.
func (ts *ThumbnailService) generateVideoThumbnail(ctx context.Context, file *models.File) (string, error) {
	utils.Logger().Info("generating video thumbnail",
		zap.String("file_id", file.ID.String()),
		zap.String("filename", file.Filename),
		zap.String("mime", file.MimeType),
		zap.Bool("ffmpeg_available", HasFFmpeg()),
	)

	if !HasFFmpeg() {
		utils.Logger().Warn("ffmpeg not available, skipping video thumbnail",
			zap.String("file_id", file.ID.String()))
		return "", nil
	}

	// 1. Get absolute path source
	videoAbs, err := ts.storage.AbsPath(file.StoragePath)
	if err != nil {
		utils.Logger().Error("video abs path failed", zap.Error(err))
		return "", err
	}
	utils.Logger().Debug("video path resolved", zap.String("path", videoAbs))

	// 2. Output ke temp file dulu (lalu resize)
	tempID := uuid.New()
	tempRelPath := filepath.ToSlash(filepath.Join(
		storage.UserThumbDir(file.UserID),
		"tmp-"+tempID.String()+".jpg",
	))
	tempAbs, err := ts.storage.AbsPath(tempRelPath)
	if err != nil {
		return "", err
	}

	// 3. Extract frame dari detik 1 (atau detik 0 kalau video pendek)
	if err := extractVideoFrame(ctx, videoAbs, tempAbs, 1); err != nil {
		utils.Logger().Warn("ffmpeg extract at 1s failed, trying 0s",
			zap.String("file_id", file.ID.String()),
			zap.Error(err))
		if err2 := extractVideoFrame(ctx, videoAbs, tempAbs, 0); err2 != nil {
			utils.Logger().Error("ffmpeg extract at 0s also failed",
				zap.String("file_id", file.ID.String()),
				zap.Error(err2))
			return "", nil // silent fail
		}
	}
	defer os.Remove(tempAbs)

	// 4. Open extracted frame & resize ke 512px
	frameFile, err := os.Open(tempAbs)
	if err != nil {
		utils.Logger().Error("open extracted frame failed", zap.Error(err))
		return "", err
	}
	img, _, err := image.Decode(frameFile)
	frameFile.Close()
	if err != nil {
		utils.Logger().Error("decode extracted frame failed", zap.Error(err))
		return "", err
	}

	thumb := resizeKeepAspect(img, ThumbSizeLarge)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, thumb, &jpeg.Options{Quality: 85}); err != nil {
		return "", err
	}

	// 5. Save final thumbnail
	thumbID := uuid.New()
	thumbRelPath := filepath.ToSlash(filepath.Join(
		storage.UserThumbDir(file.UserID),
		thumbID.String()+".jpg",
	))
	if _, err := ts.storage.Save(thumbRelPath, &buf); err != nil {
		return "", err
	}

	if err := ts.files.UpdateThumbnail(ctx, file.ID, thumbRelPath); err != nil {
		_ = ts.storage.Delete(thumbRelPath)
		return "", err
	}

	utils.Logger().Info("video thumbnail generated",
		zap.String("file_id", file.ID.String()),
		zap.String("thumb_path", thumbRelPath))

	return thumbRelPath, nil
}

// GenerateAsync jalankan generate thumbnail di goroutine.
// Error di-log saja (non-blocking).
func (ts *ThumbnailService) GenerateAsync(file *models.File) {
	go func() {
		ctx, cancel := contextWithTimeout()
		defer cancel()

		if _, err := ts.GenerateForFile(ctx, file); err != nil {
			utils.Logger().Warn("thumbnail generation failed",
				zap.String("file_id", file.ID.String()),
				zap.Error(err))
		}
	}()
}

// resizeKeepAspect resize image dengan menjaga aspect ratio (max dimension = maxSize).
// Pakai CatmullRom dari golang.org/x/image/draw untuk high quality result.
func resizeKeepAspect(src image.Image, maxSize int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	if w <= maxSize && h <= maxSize {
		return src // already small enough
	}

	var newW, newH int
	if w > h {
		newW = maxSize
		newH = h * maxSize / w
	} else {
		newH = maxSize
		newW = w * maxSize / h
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}

// contextWithTimeout create context dengan timeout untuk async ops.
func contextWithTimeout() (context.Context, context.CancelFunc) {
	return contextBackgroundTimeout()
}

// Use io.NopCloser & io.Copy to avoid unused import warning.
var _ = io.Copy
