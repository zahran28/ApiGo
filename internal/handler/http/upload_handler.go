package http

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"zaza/internal/config"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/s3"
	"zaza/internal/pkg/response"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// allowedImageExtensions adalah whitelist ekstensi file yang diizinkan untuk diupload.
var allowedImageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
}

type UploadHandler struct {
	cfg *config.Config
	s3  *s3.Client
}

func NewUploadHandler(cfg *config.Config, s3Client *s3.Client) *UploadHandler {
	return &UploadHandler{cfg: cfg, s3: s3Client}
}

func (h *UploadHandler) RegisterRoutes(r chi.Router, authMiddleware, adminMiddleware func(http.Handler) http.Handler) {
	r.Route("/admin/uploads", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Get("/signed-url", h.GetSignedURL)
	})
}

// GetSignedURL menghasilkan Presigned URL S3 Storage agar frontend bisa langsung mengupload file.
// Endpoint: GET /api/v1/admin/uploads/signed-url?filename=test.jpg&contentType=image/jpeg
func (h *UploadHandler) GetSignedURL(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AWSBucketName == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrInternalServer, "AWS Bucket Name belum dikonfigurasi"))
		return
	}

	filename := r.URL.Query().Get("filename")
	contentType := r.URL.Query().Get("contentType")
	sizeStr := r.URL.Query().Get("size")

	if filename == "" || contentType == "" || sizeStr == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Parameter 'filename', 'contentType', dan 'size' wajib diisi"))
		return
	}

	size, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil || size <= 0 {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Parameter 'size' tidak valid"))
		return
	}

	folder := r.URL.Query().Get("folder")
	maxFileSize := int64(400 * 1024) // 400 KB default
	if folder == "banners" {
		maxFileSize = 20 * 1024 * 1024 // 20 MB for banners
	}

	if size > maxFileSize {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest,
			fmt.Sprintf("Ukuran file terlalu besar. Maksimal %d KB", maxFileSize/1024)))
		return
	}

	if !strings.HasPrefix(contentType, "image/") {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Hanya menerima tipe mime 'image/*'"))
		return
	}

	// Validasi ekstensi file — whitelist untuk mencegah upload file berbahaya
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedImageExtensions[ext] {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest,
			"Ekstensi file tidak diizinkan. Hanya menerima: .jpg atau .jpeg"))
		return
	}

	// Generate a unique object name in the bucket to prevent overwriting.
	objectName := fmt.Sprintf("cms/%04d/%02d/%s%s",
		time.Now().Year(), time.Now().Month(), uuid.New().String(), ext)

	// Call S3 package to generate Signed URL (with enforced exact content-length)
	signedURL, publicURL, err := h.s3.GeneratePresignedPutURL(objectName, contentType, size, 15*time.Minute)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrInternalServer, "Gagal men-generate signed URL: "+err.Error()))
		return
	}

	res := map[string]string{
		"signed_url": signedURL,
		"public_url": publicURL,
	}

	response.OK(w, r, "Signed URL berhasil digenerate", res)
}
