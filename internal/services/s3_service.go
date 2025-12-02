package services

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/google/uuid"
)

type S3Service struct {
	client *s3.S3
	bucket string
	region string
}

func NewS3Service() *S3Service {
	// Load from environment variables
	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	secretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	region := os.Getenv("AWS_REGION")
	bucket := os.Getenv("AWS_S3_BUCKET")

	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKey,
			secretKey,
			"",
		),
	})

	if err != nil {
		panic("Failed to create AWS session: " + err.Error())
	}

	return &S3Service{
		client: s3.New(sess),
		bucket: bucket,
		region: region,
	}
}

// UploadFile uploads a file to S3 and returns the file URL
func (s *S3Service) UploadFile(file *multipart.FileHeader, folder string) (string, error) {
	// Open the file
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read file content
	buffer, err := io.ReadAll(src)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%s/%s-%d%s",
		folder,
		uuid.New().String(),
		time.Now().Unix(),
		ext,
	)

	// Detect content type
	contentType := http.DetectContentType(buffer)

	// Upload to S3
	_, err = s.client.PutObject(&s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(filename),
		Body:          bytes.NewReader(buffer),
		ContentLength: aws.Int64(file.Size),
		ContentType:   aws.String(contentType),
		// ACL:           aws.String("public-read"),
	})

	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Construct file URL
	fileURL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucket, s.region, filename)

	return fileURL, nil
}

// DeleteFile deletes a file from S3
func (s *S3Service) DeleteFile(fileURL string) error {
	// Extract key from URL
	// Example: https://bucket.s3.region.amazonaws.com/folder/filename.jpg
	parts := strings.Split(fileURL, ".amazonaws.com/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid S3 URL format")
	}

	key := parts[1]

	_, err := s.client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}

// DeleteFiles deletes multiple files from S3
func (s *S3Service) DeleteFiles(fileURLs []string) error {
	for _, url := range fileURLs {
		if err := s.DeleteFile(url); err != nil {
			// Log error but continue with other files
			fmt.Printf("Failed to delete %s: %v\n", url, err)
		}
	}
	return nil
}
