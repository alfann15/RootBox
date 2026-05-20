package utils

import (
	"path/filepath"
	"regexp"
	"strings"
)

var reservedCharsRegex = regexp.MustCompile(`[/\\:*?"<>|]`)

// SanitizeFilename hapus karakter terlarang dari filename.
// Mempertahankan extension.
func SanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = reservedCharsRegex.ReplaceAllString(name, "_")

	// Cegah hidden file diawali "." (allowed) tapi tidak allow ".." (path traversal)
	if name == "." || name == ".." || name == "" {
		return "untitled"
	}

	// Trim panjang max 255 karakter
	if len(name) > 255 {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		maxBase := 255 - len(ext)
		if maxBase > 0 {
			base = base[:maxBase]
		}
		name = base + ext
	}
	return name
}

// FileNameAndExt return (base, ext) dari filename. ext include titik.
// Contoh: "doc.pdf" → ("doc", ".pdf")
//
//	"archive.tar.gz" → ("archive.tar", ".gz")
func FileNameAndExt(filename string) (string, string) {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	return base, ext
}

// ResolveFilenameConflict membuat filename baru jika sudah ada.
// "doc.pdf" → "doc (1).pdf" jika existsCheck("doc.pdf") == true.
func ResolveFilenameConflict(filename string, exists func(string) bool) string {
	if !exists(filename) {
		return filename
	}

	base, ext := FileNameAndExt(filename)
	for i := 1; i < 1000; i++ {
		candidate := base + " (" + intToStr(i) + ")" + ext
		if !exists(candidate) {
			return candidate
		}
	}
	// Sangat jarang terjadi, fallback dengan timestamp
	return base + "_dup" + ext
}

func intToStr(i int) string {
	if i == 0 {
		return "0"
	}
	negative := i < 0
	if negative {
		i = -i
	}
	digits := []byte{}
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	if negative {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
