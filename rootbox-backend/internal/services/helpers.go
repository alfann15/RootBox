package services

import (
	"context"
	"encoding/json"
	"os"
	"time"
)

// osRemoveAll alias os.RemoveAll untuk testing flexibility.
var osRemoveAll = os.RemoveAll

// jsonUnmarshal alias json.Unmarshal.
var jsonUnmarshal = json.Unmarshal

// contextBackgroundTimeout buat context dari background dengan timeout 30s.
// Dipakai untuk async operations yang tidak boleh tergantung request context.
func contextBackgroundTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

// removeDirRecursive hapus directory rekursif dengan os.RemoveAll.
func removeDirRecursive(path string) error {
	return osRemoveAll(path)
}

// unmarshalJSON wrapper untuk json.Unmarshal (avoid extra import di tiap file).
func unmarshalJSON(data []byte, v any) error {
	return jsonUnmarshal(data, v)
}
