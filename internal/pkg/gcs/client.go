package gcs

import (
	"fmt"
	"time"

	"cloud.google.com/go/storage"
)

// GeneratePutSignedURL creates a V4 signed URL for uploading a file directly to Google Cloud Storage.
// It requires GOOGLE_APPLICATION_CREDENTIALS environment variable to be set pointing to a valid Service Account JSON key.
func GeneratePutSignedURL(bucketName, objectName, contentType string) (string, string, error) {
	opts := &storage.SignedURLOptions{
		Scheme:      storage.SigningSchemeV4,
		Method:      "PUT",
		ContentType: contentType,
		Expires:     time.Now().Add(15 * time.Minute), // Tersedia selama 15 menit
	}

	// Generate The Signed URL
	signedURL, err := storage.SignedURL(bucketName, objectName, opts)
	if err != nil {
		return "", "", fmt.Errorf("storage.SignedURL failed: %w", err)
	}

	// Buat URL Publik (URL ini yang akan di-save ke database melalui backend kita nantinya)
	publicURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", bucketName, objectName)

	return signedURL, publicURL, nil
}
