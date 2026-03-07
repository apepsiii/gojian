package storage

import (
	"net/textproto"
	"mime/multipart"
	"testing"
)

func makeHeader(filename, contentType string, size int64) *multipart.FileHeader {
	h := &multipart.FileHeader{
		Filename: filename,
		Size:     size,
		Header:   make(textproto.MIMEHeader),
	}
	h.Header.Set("Content-Type", contentType)
	return h
}

func TestValidateUploadAcceptsValidJPEG(t *testing.T) {
	h := makeHeader("photo.jpg", "image/jpeg", 1<<20)
	if err := ValidateUpload(h, ValidationOptions{}); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidateUploadAcceptsValidPDF(t *testing.T) {
	h := makeHeader("document.pdf", "application/pdf", 2<<20)
	if err := ValidateUpload(h, ValidationOptions{}); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidateUploadRejectsFileTooLarge(t *testing.T) {
	h := makeHeader("big.jpg", "image/jpeg", 20<<20) // 20 MiB > 10 MiB default
	if err := ValidateUpload(h, ValidationOptions{}); err == nil {
		t.Fatal("expected error for oversized file")
	}
}

func TestValidateUploadRejectsInvalidMIME(t *testing.T) {
	h := makeHeader("script.js", "application/javascript", 1024)
	if err := ValidateUpload(h, ValidationOptions{}); err == nil {
		t.Fatal("expected error for disallowed MIME type")
	}
}

func TestValidateUploadRejectsInvalidExtension(t *testing.T) {
	h := makeHeader("malware.exe", "image/jpeg", 1024)
	if err := ValidateUpload(h, ValidationOptions{}); err == nil {
		t.Fatal("expected error for disallowed extension")
	}
}

func TestValidateUploadRejectsMIMEExtMismatch(t *testing.T) {
	// Claims to be PDF but has .jpg extension
	h := makeHeader("trick.jpg", "application/pdf", 1024)
	if err := ValidateUpload(h, ValidationOptions{}); err == nil {
		t.Fatal("expected error for MIME/extension mismatch")
	}
}

func TestValidateUploadRespectsCustomMaxBytes(t *testing.T) {
	h := makeHeader("small.png", "image/png", 500*1024) // 500 KB
	opts := ValidationOptions{MaxBytes: 100 * 1024}     // max 100 KB
	if err := ValidateUpload(h, opts); err == nil {
		t.Fatal("expected error for file exceeding custom max size")
	}
}

func TestValidateUploadAcceptsJPEGWithJpegExtension(t *testing.T) {
	h := makeHeader("photo.jpeg", "image/jpeg", 512*1024)
	if err := ValidateUpload(h, ValidationOptions{}); err != nil {
		t.Fatalf("expected no error for .jpeg extension, got: %v", err)
	}
}
