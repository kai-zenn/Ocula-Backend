package filestorage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Config berisi pengaturan koneksi untuk object store yang kompatibel dengan S3.
// Neon Object Storage memerlukan pengalamatan path-style.
type S3Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	MaxBytes        int64
}

// S3FileStorage menyimpan lampiran materi di dalam bucket yang kompatibel dengan S3.
type S3FileStorage struct {
	client   *s3.Client
	bucket   string
	maxBytes int64
}

var _ IFileStorage = (*S3FileStorage)(nil)

// NewS3FileStorage membuat klien S3 yang dikonfigurasi untuk Neon Object Storage.
func NewS3FileStorage(cfg S3Config) (*S3FileStorage, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	parsedEndpoint, err := url.ParseRequestURI(endpoint)
	if err != nil || parsedEndpoint.Scheme == "" || parsedEndpoint.Host == "" {
		return nil, errors.New("filestorage: invalid S3 endpoint URL")
	}
	if cfg.Region == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, errors.New("filestorage: S3 region, bucket and credentials are required")
	}
	if cfg.MaxBytes < 1 {
		return nil, errors.New("filestorage: maximum file size must be positive")
	}

	awsConfig := aws.Config{
		Region: cfg.Region,
		Credentials: staticCredentialsProvider{
			accessKeyID:     cfg.AccessKeyID,
			secretAccessKey: cfg.SecretAccessKey,
		},
	}
	client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.EndpointResolver = s3.EndpointResolverFromURL(endpoint)
		options.UsePathStyle = true
	})

	return &S3FileStorage{
		client:   client,
		bucket:   cfg.Bucket,
		maxBytes: cfg.MaxBytes,
	}, nil
}

type staticCredentialsProvider struct {
	accessKeyID     string
	secretAccessKey string
}

func (p staticCredentialsProvider) Retrieve(context.Context) (aws.Credentials, error) {
	return aws.Credentials{
		AccessKeyID:     p.accessKeyID,
		SecretAccessKey: p.secretAccessKey,
		Source:          "Neon Object Storage",
	}, nil
}

func (s *S3FileStorage) Save(ctx context.Context, key string, src io.Reader) (int64, error) {
	if err := validateObjectKey(key); err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	// Lampiran memiliki batas ukuran yang telah dikonfigurasi. Buffering membuat panjang
	// request tetap eksplisit dan menghindari streaming tanpa panjang pasti untuk batas ukuran kecil ini.
	data, err := io.ReadAll(io.LimitReader(ctxReader{ctx: ctx, r: src}, s.maxBytes+1))
	if err != nil {
		return 0, fmt.Errorf("filestorage: read upload: %w", err)
	}
	if int64(len(data)) > s.maxBytes {
		return 0, ErrFileTooLarge
	}

	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: int64(len(data)),
	})
	if err != nil {
		return 0, fmt.Errorf("filestorage: upload object: %w", err)
	}
	return int64(len(data)), nil
}

func (s *S3FileStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := validateObjectKey(key); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var apiErr interface{ ErrorCode() string }
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound") {
			return nil, fmt.Errorf("filestorage: object %q: %w", key, fs.ErrNotExist)
		}
		return nil, fmt.Errorf("filestorage: download object: %w", err)
	}
	return output.Body, nil
}

func (s *S3FileStorage) Delete(ctx context.Context, key string) error {
	if err := validateObjectKey(key); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("filestorage: delete object: %w", err)
	}
	return nil
}

func validateObjectKey(key string) error {
	if key == "" || strings.TrimSpace(key) != key || strings.HasPrefix(key, "/") || path.Clean(key) != key || strings.Contains(key, "\\") {
		return errors.New("filestorage: invalid object key")
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("filestorage: invalid object key")
		}
	}
	return nil
}