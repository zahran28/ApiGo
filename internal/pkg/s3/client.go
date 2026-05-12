package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"zaza/internal/config"
)

// Client provides S3 operations.
type Client struct {
	accessKey  string
	secretKey  string
	region     string
	bucketName string
	publicURL  string
}

// NewClient creates a new S3 client from config.
func NewClient(cfg *config.Config) *Client {
	return &Client{
		accessKey:  cfg.AWSAccessKey,
		secretKey:  cfg.AWSSecretKey,
		region:     cfg.AWSRegion,
		bucketName: cfg.AWSBucketName,
		publicURL:  cfg.AWSPublicURL,
	}
}

// GeneratePresignedPutURL generates a presigned PUT URL for uploading to AWS S3.
// The URL expires after the given duration. If contentLength is > 0, it signs the exact length.
// Returns (presignedURL, publicURL, error).
func (c *Client) GeneratePresignedPutURL(objectKey, contentType string, contentLength int64, expiry time.Duration) (string, string, error) {
	if c.accessKey == "" || c.secretKey == "" || c.region == "" {
		return "", "", fmt.Errorf("AWS credentials/region not configured")
	}

	host := fmt.Sprintf("%s.s3.%s.amazonaws.com", c.bucketName, c.region)
	endpoint := fmt.Sprintf("https://%s", host)

	now := time.Now().UTC()
	datestamp := now.Format("20060102")
	amzDate := now.Format("20060102T150405Z")
	service := "s3"

	credentialScope := fmt.Sprintf("%s/%s/%s/aws4_request", datestamp, c.region, service)
	credential := fmt.Sprintf("%s/%s", c.accessKey, credentialScope)

	expirySeconds := int(expiry.Seconds())
	if expirySeconds > 604800 {
		expirySeconds = 604800 // max 7 days
	}

	// Canonical query string parameters (sorted)
	params := map[string]string{
		"X-Amz-Algorithm":     "AWS4-HMAC-SHA256",
		"X-Amz-Credential":    credential,
		"X-Amz-Date":          amzDate,
		"X-Amz-Expires":       fmt.Sprintf("%d", expirySeconds),
		"X-Amz-SignedHeaders": "content-type;host",
	}

	// Build canonical query string
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var queryParts []string
	for _, k := range keys {
		// Do not escape tilde as per AWS specs
		escapedValue := strings.ReplaceAll(url.QueryEscape(params[k]), "+", "%20")
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", url.QueryEscape(k), escapedValue))
	}
	canonicalQueryString := strings.Join(queryParts, "&")

	var canonicalHeaders string
	var signedHeaders string
	if contentLength > 0 {
		canonicalHeaders = fmt.Sprintf("content-length:%d\ncontent-type:%s\nhost:%s\n", contentLength, contentType, host)
		signedHeaders = "content-length;content-type;host"
	} else {
		canonicalHeaders = fmt.Sprintf("content-type:%s\nhost:%s\n", contentType, host)
		signedHeaders = "content-type;host"
	}

	params["X-Amz-SignedHeaders"] = signedHeaders

	// Build canonical query string again because we modified params
	keys = make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	queryParts = nil
	for _, k := range keys {
		escapedValue := strings.ReplaceAll(url.QueryEscape(params[k]), "+", "%20")
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", url.QueryEscape(k), escapedValue))
	}
	canonicalQueryString = strings.Join(queryParts, "&")

	// Canonical request
	// Note: the URL path in the canonical request needs to be absolute `/objectKey`
	canonicalRequest := fmt.Sprintf("PUT\n/%s\n%s\n%s\n%s\nUNSIGNED-PAYLOAD",
		objectKey, canonicalQueryString, canonicalHeaders, signedHeaders)

	// String to sign
	hasher := sha256.New()
	hasher.Write([]byte(canonicalRequest))
	canonicalRequestHash := hex.EncodeToString(hasher.Sum(nil))

	stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s", amzDate, credentialScope, canonicalRequestHash)

	// Signing key
	signingKey := getSignatureKey(c.secretKey, datestamp, c.region, service)

	// Signature
	mac := hmac.New(sha256.New, signingKey)
	mac.Write([]byte(stringToSign))
	signature := hex.EncodeToString(mac.Sum(nil))

	presignedURL := fmt.Sprintf("%s/%s?%s&X-Amz-Signature=%s", endpoint, objectKey, canonicalQueryString, signature)

	publicURL := ""
	if c.publicURL != "" {
		publicURL = fmt.Sprintf("%s/%s", strings.TrimRight(c.publicURL, "/"), objectKey)
	} else {
		publicURL = fmt.Sprintf("%s/%s", endpoint, objectKey) // using direct S3 URL
	}

	return presignedURL, publicURL, nil
}

func getSignatureKey(key, dateStamp, regionName, serviceName string) []byte {
	kDate := hmacSHA256([]byte("AWS4"+key), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(regionName))
	kService := hmacSHA256(kRegion, []byte(serviceName))
	kSigning := hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}
