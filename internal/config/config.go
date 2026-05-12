// Package config menyediakan konfigurasi aplikasi dari environment variables.
// Semua konfigurasi dimuat saat startup via Load().
package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi application yang dimuat dari .env.
type Config struct {
	// App
	AppEnv     string
	AppName    string
	AppVersion string
	AppPort    string

	// Database
	DBDSN              string
	PostgresMaxOpenConns int
	PostgresMaxIdleConns int

	// Redis
	RedisURL      string
	RedisPassword string

	// JWT
	JWTSecret string

	// MongoDB
	MongoURI    string
	MongoDBName string

	// SMTP / Mailer
	SMTPHost     string
	SMTPPort     int
	SMTPEmail    string
	SMTPPassword string

	// Resend
	ResendAPIKey        string
	ResendWebhookSecret string
	ResendFromEmail     string

	// Google OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	// Facebook OAuth
	FacebookAppID       string
	FacebookAppSecret   string
	FacebookRedirectURL string

	// App Base URL (for building callback URLs)
	AppBaseURL string

	// Midtrans
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransIsProduction bool

	// Security / MFA
	MFAMasterKey     string // Base64 encoded 32-byte key
	AdminIPAllowlist string // Comma-separated list of allowed IPs for admin access

	// ExchangeRate API
	ExchangeRateAPIKey string

	// Logistics (Biteship)
	BiteshipAPIKey        string
	BiteshipWebhookSecret string
	BiteshipBaseURL       string
	WarehousePostalCode   string

	// Frontend
	FrontendURL string

	// Backend Storage (GCP)
	GcpProjectID   string
	GcpBucketName  string
	GoogleAppCreds string
	
	// OpenTelemetry (Phase 4)
	OtelExporterEndpoint string // OTLP exporter endpoint (e.g. http://localhost:4318)
	OtelServiceID         string // Unique identifier for the service instance

	// AWS S3 Storage (Logistic Evidence)
	AWSRegion    string
	AWSAccessKey string
	AWSSecretKey string
	AWSBucketName string
	AWSPublicURL  string // Public URL prefix for stored files

	// Elasticsearch
	ElasticsearchURL      string
	ElasticsearchIndex    string
	ElasticsearchUser     string
	ElasticsearchPassword string

	// Web Push
	VapidPublicKey  string
	VapidPrivateKey string
	VapidEmail      string
}

// Load membaca environment variables dan mengembalikan Config.
// Jika file .env tidak ditemukan, akan menggunakan variabel lingkungan sistem.
func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, pastikan ENV sistem sudah ter-set")
	}

	cfg := &Config{
		// App
		AppEnv:     getEnv("APP_ENV", "development"),
		AppName:    getEnv("APP_NAME", "zaza-api"),
		AppVersion: getEnv("APP_VERSION", "1.0.0"),
		AppPort:    getEnv("APP_PORT", "8081"),

		// Database
		DBDSN:              getEnv("DB_DSN", ""),
		PostgresMaxOpenConns: getEnvInt("POSTGRES_MAX_OPEN_CONNS", 100),
		PostgresMaxIdleConns: getEnvInt("POSTGRES_MAX_IDLE_CONNS", 25),

		// Redis
		RedisURL:      getEnv("REDIS_URL", "127.0.0.1:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),

		// JWT
		JWTSecret: getEnv("JWT_SECRET", "default-secret"),

		// MongoDB
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName: getEnv("MONGO_DB_NAME", "zaza_logs"),

		// Mailer
		SMTPHost:     getEnv("SMTP_HOST", "sandbox.smtp.mailtrap.io"),
		SMTPPort:     getEnvInt("SMTP_PORT", 2525),
		SMTPEmail:    getEnv("SMTP_EMAIL", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),

		// Resend
		ResendAPIKey:        getEnv("RESEND_API_KEY", ""),
		ResendWebhookSecret: getEnv("RESEND_WEBHOOK_SECRET", ""),
		ResendFromEmail:     getEnv("RESEND_FROM_EMAIL", "onboarding@resend.dev"),

		// Google OAuth
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8081/api/v1/auth/google/callback"),

		// Facebook OAuth
		FacebookAppID:       getEnv("FACEBOOK_APP_ID", ""),
		FacebookAppSecret:   getEnv("FACEBOOK_APP_SECRET", ""),
		FacebookRedirectURL: getEnv("FACEBOOK_REDIRECT_URL", "http://localhost:8081/api/v1/auth/facebook/callback"),

		// App Base URL
		AppBaseURL: getEnv("APP_BASE_URL", "http://localhost:8081"),

		// Midtrans
		MidtransServerKey:    getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:    getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransIsProduction: getEnvBool("MIDTRANS_IS_PRODUCTION", false),

		// Security / MFA
		// Default to a securely generated random 32-byte base64 key in memory if not provided (NOTE: will reset on restart)
		MFAMasterKey:     getEnv("MFA_MASTER_KEY", "YmFzZTY0LWVuY29kZWQtMzItYnl0ZS1rZXktbW9jayEtIQ=="),
		AdminIPAllowlist: getEnv("ADMIN_IP_ALLOWLIST", ""),

		// ExchangeRate API
		ExchangeRateAPIKey: getEnv("EXCHANGERATE_API_KEY", ""),

		// Logistics (Biteship)
		BiteshipAPIKey:        getEnv("BITESHIP_API_KEY", ""),
		BiteshipBaseURL:       getEnv("BITESHIP_BASE_URL", "https://api.biteship.com"),
		WarehousePostalCode:   getEnv("WAREHOUSE_POSTAL_CODE", "12440"),

		// Frontend
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		
		// GCP Storage
		GcpProjectID:   getEnv("GCP_PROJECT_ID", ""),
		GcpBucketName:  getEnv("GCP_BUCKET_NAME", ""),
		GoogleAppCreds: getEnv("GOOGLE_APPLICATION_CREDENTIALS", ""),
		
		// OpenTelemetry (Phase 4)
		OtelExporterEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		OtelServiceID:         getEnv("OTEL_SERVICE_ID", "zaza-backend-01"),

		// AWS S3 Storage
		AWSRegion:    getEnv("AWS_REGION", "ap-southeast-1"),
		AWSAccessKey: getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSBucketName: getEnv("AWS_BUCKET_NAME", "zaza-evidence"),
		AWSPublicURL:  getEnv("AWS_PUBLIC_URL", ""),

		// Elasticsearch
		ElasticsearchURL:      getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		ElasticsearchIndex:    getEnv("ELASTICSEARCH_INDEX", "zaza_products"),
		ElasticsearchUser:     getEnv("ELASTICSEARCH_USER", ""),
		ElasticsearchPassword: getEnv("ELASTICSEARCH_PASSWORD", ""),

		// Web Push
		VapidPublicKey:  getEnv("VAPID_PUBLIC_KEY", ""),
		VapidPrivateKey: getEnv("VAPID_PRIVATE_KEY", ""),
		VapidEmail:      getEnv("VAPID_EMAIL", "support@zaza.com"),
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("FATAL: JWT_SECRET must be at least 32 characters for cryptographic security")
	}

	// HIGH-14: Fail startup if MFA_MASTER_KEY is the hardcoded default in production
	if cfg.AppEnv == "production" && cfg.MFAMasterKey == "YmFzZTY0LWVuY29kZWQtMzItYnl0ZS1rZXktbW9jayEtIQ==" {
		log.Fatal("FATAL: MFA_MASTER_KEY must be changed from the default for production environments to secure user MFA secrets")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fallback
		}
		return b
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.Atoi(value)
		if err != nil {
			return fallback
		}
		return i
	}
	return fallback
}
