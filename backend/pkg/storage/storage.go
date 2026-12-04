package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	ErrInvalidPath         = errors.New("path berkas tidak valid")
	ErrNotFound            = errors.New("berkas tidak ditemukan")
	ErrPresignNotSupported = errors.New("presigned URL hanya didukung pada mode S3")
)

// Config holds configuration for object storage (S3-compatible) with local filesystem fallback.
type Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	UploadDir       string
}

// Storage abstracts private/public file persistence across S3-compatible object storage and local disk.
type Storage interface {
	Upload(ctx context.Context, relPath string, data io.Reader, size int64, contentType string) (string, error)
	Open(ctx context.Context, relPath string) (io.ReadCloser, string, int64, error)
	PresignGetURL(ctx context.Context, relPath string, expires time.Duration) (string, error)
	IsS3() bool
}

// New initializes an S3-compatible storage adapter when Bucket and Endpoint are configured,
// otherwise falling back to local disk storage at UploadDir.
func New(ctx context.Context, cfg Config) (Storage, error) {
	if strings.TrimSpace(cfg.Bucket) != "" && strings.TrimSpace(cfg.Endpoint) != "" {
		return newS3Storage(ctx, cfg)
	}
	return NewLocalStorage(cfg.UploadDir), nil
}

// LocalStorage stores and reads files under a local base directory.
type LocalStorage struct {
	baseDir string
}

// NewLocalStorage creates a LocalStorage rooted at uploadDir (defaults to "./uploads").
func NewLocalStorage(uploadDir string) *LocalStorage {
	dir := strings.TrimSpace(uploadDir)
	if dir == "" {
		dir = "./uploads"
	}
	return &LocalStorage{baseDir: dir}
}

func (l *LocalStorage) IsS3() bool {
	return false
}

func (l *LocalStorage) Upload(_ context.Context, relPath string, data io.Reader, _ int64, _ string) (string, error) {
	cleanRel, err := normalizeRelPath(relPath)
	if err != nil {
		return "", err
	}

	destPath := filepath.Join(l.baseDir, filepath.FromSlash(cleanRel))
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori penyimpanan: %w", err)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("gagal membuat berkas lokal: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, data); err != nil {
		return "", fmt.Errorf("gagal menulis berkas lokal: %w", err)
	}

	return cleanRel, nil
}

func (l *LocalStorage) Open(_ context.Context, relPath string) (io.ReadCloser, string, int64, error) {
	cleanRel, err := normalizeRelPath(relPath)
	if err != nil {
		return nil, "", 0, err
	}

	fullPath := filepath.Join(l.baseDir, filepath.FromSlash(cleanRel))
	f, err := os.Open(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", 0, ErrNotFound
		}
		return nil, "", 0, fmt.Errorf("gagal membuka berkas lokal: %w", err)
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, "", 0, fmt.Errorf("gagal membaca metadata berkas lokal: %w", err)
	}

	return f, detectContentType(cleanRel, ""), info.Size(), nil
}

func (l *LocalStorage) PresignGetURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return "", ErrPresignNotSupported
}

// S3Storage stores and reads objects from an S3-compatible bucket (e.g. Backblaze B2).
type S3Storage struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
}

func newS3Storage(ctx context.Context, cfg Config) (*S3Storage, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}

	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = "us-east-1"
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				strings.TrimSpace(cfg.AccessKeyID),
				strings.TrimSpace(cfg.SecretAccessKey),
				"",
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat konfigurasi AWS SDK S3: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(endpoint)
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})

	return &S3Storage{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		bucket:        strings.TrimSpace(cfg.Bucket),
	}, nil
}

func (s *S3Storage) IsS3() bool {
	return true
}

func (s *S3Storage) Upload(ctx context.Context, relPath string, data io.Reader, size int64, contentType string) (string, error) {
	cleanRel, err := normalizeRelPath(relPath)
	if err != nil {
		return "", err
	}

	ct := detectContentType(cleanRel, contentType)
	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(cleanRel),
		Body:        data,
		ContentType: aws.String(ct),
	}
	if size > 0 {
		input.ContentLength = aws.Int64(size)
	}

	if _, err := s.client.PutObject(ctx, input); err != nil {
		return "", fmt.Errorf("gagal mengunggah berkas ke S3: %w", err)
	}

	return cleanRel, nil
}

func (s *S3Storage) Open(ctx context.Context, relPath string) (io.ReadCloser, string, int64, error) {
	cleanRel, err := normalizeRelPath(relPath)
	if err != nil {
		return nil, "", 0, err
	}

	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(cleanRel),
	})
	if err != nil {
		return nil, "", 0, fmt.Errorf("gagal mengunduh berkas dari S3: %w", err)
	}

	ct := detectContentType(cleanRel, aws.ToString(out.ContentType))
	size := aws.ToInt64(out.ContentLength)
	return out.Body, ct, size, nil
}

func (s *S3Storage) PresignGetURL(ctx context.Context, relPath string, expires time.Duration) (string, error) {
	cleanRel, err := normalizeRelPath(relPath)
	if err != nil {
		return "", err
	}
	if expires <= 0 {
		expires = 15 * time.Minute
	}

	presigned, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(cleanRel),
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return "", fmt.Errorf("gagal membuat presigned URL S3: %w", err)
	}

	return presigned.URL, nil
}

// normalizeRelPath cleans and validates a relative storage key so it satisfies
// mosque_verif_path_chk (no leading slash, no scheme, and no ".." traversal).
func normalizeRelPath(relPath string) (string, error) {
	p := strings.TrimSpace(filepath.ToSlash(relPath))
	p = strings.TrimLeft(p, "/")
	if p == "" {
		return "", ErrInvalidPath
	}

	if strings.Contains(p, ":") || strings.Contains(p, "..") {
		return "", ErrInvalidPath
	}

	cleaned := path.Clean(p)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", ErrInvalidPath
	}

	return cleaned, nil
}

func detectContentType(relPath, provided string) string {
	if provided != "" && provided != "application/octet-stream" {
		return provided
	}
	if ext := strings.ToLower(path.Ext(relPath)); ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			return ct
		}
		switch ext {
		case ".pdf":
			return "application/pdf"
		case ".jpg", ".jpeg":
			return "image/jpeg"
		case ".png":
			return "image/png"
		}
	}
	return "application/octet-stream"
}
