package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cbt_apep/internal/config"
	"cbt_apep/internal/http/response"
	"cbt_apep/internal/storage"

	"github.com/labstack/echo/v4"
)

// UploadHandler handles file upload endpoints.
type UploadHandler struct {
	cfg *config.Config
}

// NewUploadHandler constructs a new UploadHandler.
func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

// Upload handles POST /admin/upload
//
// Accepts a multipart/form-data request with a single "file" field.
// Validates MIME type, extension, and size against the storage whitelist
// (K3) before writing to disk under the configured STORAGE_BASE_PATH.
//
// Returns the stored filename (relative to the storage base path) and
// original upload metadata.
func (h *UploadHandler) Upload(c echo.Context) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "file field is required", nil)
	}

	// K3: security validation — MIME whitelist, extension whitelist, MIME↔ext match, size
	opts := storage.ValidationOptions{
		MaxBytes: h.cfg.Limits.RequestBodyBytes,
	}
	if err := storage.ValidateUpload(fh, opts); err != nil {
		return response.Error(c, http.StatusUnprocessableEntity, fmt.Sprintf("upload rejected: %s", err.Error()), nil)
	}

	// Build a collision-resistant, safe filename from timestamp + validated extension only.
	// The original filename is never used in the stored path.
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	safeName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	destPath := filepath.Join(h.cfg.Storage.BasePath, safeName)

	if err := os.MkdirAll(h.cfg.Storage.BasePath, 0o750); err != nil {
		return response.Error(c, http.StatusInternalServerError, "storage unavailable", nil)
	}

	src, err := fh.Open()
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "cannot open uploaded file", nil)
	}
	defer src.Close()

	dst, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "cannot write file", nil)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return response.Error(c, http.StatusInternalServerError, "file write failed", nil)
	}

	return response.JSON(c, http.StatusCreated, "uploaded", map[string]string{
		"path":          safeName,
		"original_name": fh.Filename,
		"content_type":  fh.Header.Get("Content-Type"),
	}, nil)
}
