package utils

import (
	"path/filepath"
	"strings"
)

// dangerousExtensions adalah daftar extension yang berbahaya untuk diupload.
// Bisa di-bypass kalau admin enable allowed_file_types = "*".
var dangerousExtensions = map[string]bool{
	".exe":  true,
	".bat":  true,
	".cmd":  true,
	".com":  true,
	".scr":  true,
	".vbs":  true,
	".js":   true, // bisa diserve sebagai script
	".jar":  true,
	".msi":  true,
	".dll":  true,
	".sh":   true,
	".ps1":  true,
	".psm1": true,
}

// IsDangerousExtension cek apakah extension berbahaya.
func IsDangerousExtension(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return dangerousExtensions[ext]
}

// IsExtensionAllowed cek extension terhadap allowlist.
// Jika allowedTypes = "*" → semua diizinkan.
// Jika allowedTypes = ["jpg", "pdf"] → hanya itu yang diizinkan.
func IsExtensionAllowed(filename string, allowedTypes []string) bool {
	if len(allowedTypes) == 0 {
		return true
	}
	for _, t := range allowedTypes {
		if t == "*" {
			return true
		}
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	for _, allowed := range allowedTypes {
		if strings.ToLower(strings.TrimPrefix(allowed, ".")) == ext {
			return true
		}
	}
	return false
}

// VerifyMimeMatchesExtension cek apakah MIME type yang terdeteksi konsisten
// dengan extension. Mencegah file polymorphic (e.g. .jpg yang isinya .exe).
// Return true kalau konsisten atau MIME generic (octet-stream).
func VerifyMimeMatchesExtension(filename, detectedMime string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	mime := strings.ToLower(detectedMime)

	// Generic types selalu OK (tidak cukup info untuk validasi)
	if strings.HasPrefix(mime, "application/octet-stream") {
		return true
	}

	// Mapping extension → expected mime prefix
	expectedPrefix := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".webp": "image/webp",
		".bmp":  "image/",
		".svg":  "image/svg",
		".pdf":  "application/pdf",
		".mp3":  "audio/",
		".mp4":  "video/",
		".mov":  "video/",
		".webm": "video/",
		".zip":  "application/zip",
		".txt":  "text/",
		".html": "text/html",
		".csv":  "text/",
		".json": "application/json",
		".xml":  "application/xml",
	}

	expected, ok := expectedPrefix[ext]
	if !ok {
		return true // tidak ada mapping = skip strict check
	}

	return strings.HasPrefix(mime, expected) || strings.Contains(mime, expected)
}
