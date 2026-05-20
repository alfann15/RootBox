package utils

import (
	"io"
	"net/http"
	"strings"
)

// File category untuk filter & UI.
const (
	CategoryImage    = "image"
	CategoryVideo    = "video"
	CategoryAudio    = "audio"
	CategoryDocument = "document"
	CategoryArchive  = "archive"
	CategoryText     = "text"
	CategoryOther    = "other"
)

// DetectMimeFromReader detect mime type dari first 512 bytes.
// Reader akan di-consume 512 bytes; gunakan dengan io.MultiReader untuk preserve.
func DetectMimeFromReader(r io.Reader) (string, []byte, error) {
	buf := make([]byte, 512)
	n, err := io.ReadFull(r, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", nil, err
	}
	buf = buf[:n]
	mime := http.DetectContentType(buf)
	return mime, buf, nil
}

// CategorizeMime memetakan mime type ke kategori file.
func CategorizeMime(mime string) string {
	mime = strings.ToLower(mime)
	switch {
	case strings.HasPrefix(mime, "image/"):
		return CategoryImage
	case strings.HasPrefix(mime, "video/"):
		return CategoryVideo
	case strings.HasPrefix(mime, "audio/"):
		return CategoryAudio
	case strings.HasPrefix(mime, "text/"):
		return CategoryText
	}

	// Documents
	switch mime {
	case "application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/vnd.oasis.opendocument.text",
		"application/vnd.oasis.opendocument.spreadsheet":
		return CategoryDocument
	}

	// Archives
	switch mime {
	case "application/zip",
		"application/x-7z-compressed",
		"application/x-rar-compressed",
		"application/x-rar",
		"application/gzip",
		"application/x-gzip",
		"application/x-tar",
		"application/x-bzip2":
		return CategoryArchive
	}

	return CategoryOther
}

// IsImageMime cek apakah mime adalah image.
func IsImageMime(mime string) bool {
	return strings.HasPrefix(strings.ToLower(mime), "image/")
}

// IsVideoMime cek apakah mime adalah video.
func IsVideoMime(mime string) bool {
	return strings.HasPrefix(strings.ToLower(mime), "video/")
}
