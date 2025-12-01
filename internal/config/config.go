package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                    string
	MongoURI                string
	MongoDatabase           string
	JWTSecret               string
	JWTExpirationHours      int
	JWTRefreshExpirationHrs int
	AllowedOrigins          []string
	MaxUploadSize           int64
	UploadPath              string
	AWSAccessKeyID          string
	AWSSecretAccessKey      string
	AWSRegion               string
	AWSS3Bucket             string
}

func LoadConfig() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	jwtExpHrs, _ := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "72"))
	jwtRefreshHrs, _ := strconv.Atoi(getEnv("JWT_REFRESH_EXPIRATION_HOURS", "720"))
	maxUpload, _ := strconv.ParseInt(getEnv("MAX_UPLOAD_SIZE", "5242880"), 10, 64)

	return &Config{
		Port:                    getEnv("PORT", "8080"),
		MongoURI:                getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDatabase:           getEnv("MONGODB_DATABASE", "beauty_store"),
		JWTSecret:               getEnv("JWT_SECRET", "0x3556f22b@xx69$"),
		JWTExpirationHours:      jwtExpHrs,
		JWTRefreshExpirationHrs: jwtRefreshHrs,
		AllowedOrigins:          []string{getEnv("ALLOWED_ORIGINS", "*")},
		MaxUploadSize:           maxUpload,
		UploadPath:              getEnv("UPLOAD_PATH", "./uploads"),
		AWSAccessKeyID:          getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey:      getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSRegion:               getEnv("AWS_REGION", "us-east-1"),
		AWSS3Bucket:             getEnv("AWS_S3_BUCKET", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
