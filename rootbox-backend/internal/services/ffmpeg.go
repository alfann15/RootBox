package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"go.uber.org/zap"
)

// ffmpegPath cached path ke ffmpeg executable.
// Di-detect saat startup, "" kalau tidak ada.
var ffmpegPath string

func init() {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		ffmpegPath = path
	}
}

// HasFFmpeg return true kalau ffmpeg tersedia di system.
func HasFFmpeg() bool {
	return ffmpegPath != ""
}

// extractVideoFrame extract frame dari video di timestamp tertentu.
// Output disimpan ke outputPath sebagai JPEG.
// Return error kalau ffmpeg tidak ada atau extract gagal.
func extractVideoFrame(ctx context.Context, videoPath, outputPath string, timeSec int) error {
	if ffmpegPath == "" {
		return errors.New("ffmpeg not available")
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create thumb dir: %w", err)
	}

	// ffmpeg -i input -ss 00:00:01 -frames:v 1 -q:v 2 -y output.jpg
	args := []string{
		"-loglevel", "error",
		"-i", videoPath,
		"-ss", fmt.Sprintf("00:00:%02d", timeSec),
		"-frames:v", "1",
		"-q:v", "2", // 1-31, lower = better quality
		"-y",        // overwrite
		outputPath,
	}

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		utils.Logger().Warn("ffmpeg failed",
			zap.String("video", videoPath),
			zap.String("output", string(out)),
			zap.Error(err))
		return err
	}
	return nil
}
