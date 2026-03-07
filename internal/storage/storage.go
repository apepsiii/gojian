// Package storage provides file upload validation and storage abstraction.
// Enforcement rules (K3):
//   - Allowed MIME types: whitelist-only
//   - Allowed file extensions: whitelist-only (must match MIME type)
//   - Max file size: enforced per-upload, configurable
//
// No file bytes are written to disk in this layer — the caller decides where
// to persist. This package only validates the incoming multipart header.
package storage

import (
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

// DefaultMaxBytes is the default maximum upload size (10 MiB).
const DefaultMaxBytes int64 = 10 << 20

// Sentinel errors returned by ValidateUpload.
var (
	ErrFileTooLarge    = errors.New("file exceeds maximum allowed size")
	ErrInvalidMIME     = errors.New("file MIME type is not allowed")
	ErrInvalidExt      = errors.New("file extension is not allowed")
	ErrMIMEExtMismatch = errors.New("file extension does not match declared MIME type")
)

// AllowedMIMETypes is the closed whitelist of permitted MIME types for uploads.
// Add entries here when new content types are needed.
var AllowedMIMETypes = map[string]bool{
	"image/jpeg":       true,
	"image/png":        true,
	"image/gif":        true,
	"image/webp":       true,
	"application/pdf":  true,
	"audio/mpeg":       true, // mp3
	"video/mp4":        true,
}

// AllowedExtensions is the closed whitelist of permitted file extensions.
// Extensions must be lowercase and include the leading dot.
var AllowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".mp3":  true,
	".mp4":  true,
}

// mimeToExpectedExts maps each allowed MIME type to the set of extensions that
// are valid for that type. Prevents extension spoofing (e.g. .exe with image/jpeg).
var mimeToExpectedExts = map[string][]string{
	"image/jpeg":      {".jpg", ".jpeg"},
	"image/png":       {".png"},
	"image/gif":       {".gif"},
	"image/webp":      {".webp"},
	"application/pdf": {".pdf"},
	"audio/mpeg":      {".mp3"},
	"video/mp4":       {".mp4"},
}

// ValidationOptions holds per-upload configuration.
type ValidationOptions struct {
	// MaxBytes overrides DefaultMaxBytes when > 0.
	MaxBytes int64
}

// ValidateUpload checks a multipart file header against the security rules.
// It does NOT open or read the file contents (content-sniffing is the
// responsibility of the storage driver at write time).
//
// Returns a descriptive sentinel error on failure or nil on success.
func ValidateUpload(header *multipart.FileHeader, opts ValidationOptions) error {
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}

	// 1. Size check
	if header.Size > maxBytes {
		return fmt.Errorf("%w: size %d > max %d bytes", ErrFileTooLarge, header.Size, maxBytes)
	}

	// 2. MIME type check (from Content-Type header in the multipart part)
	contentType := header.Header.Get("Content-Type")
	// Strip parameters e.g. "image/jpeg; charset=utf-8" → "image/jpeg"
	if idx := strings.IndexByte(contentType, ';'); idx >= 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}
	contentType = strings.ToLower(contentType)
	if !AllowedMIMETypes[contentType] {
		return fmt.Errorf("%w: %q", ErrInvalidMIME, contentType)
	}

	// 3. Extension check
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedExtensions[ext] {
		return fmt.Errorf("%w: %q", ErrInvalidExt, ext)
	}

	// 4. MIME ↔ extension consistency check
	allowedExtsForMIME, ok := mimeToExpectedExts[contentType]
	if !ok {
		return fmt.Errorf("%w: no extension mapping for %q", ErrMIMEExtMismatch, contentType)
	}
	matched := false
	for _, e := range allowedExtsForMIME {
		if e == ext {
			matched = true
			break
		}
	}
	if !matched {
		return fmt.Errorf("%w: extension %q not valid for MIME type %q", ErrMIMEExtMismatch, ext, contentType)
	}

	return nil
}
