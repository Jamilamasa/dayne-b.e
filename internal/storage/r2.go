package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/dayn/dayne-be/internal/config"
	"github.com/google/uuid"
)

type Client struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	expiresIn     time.Duration
}

type PresignUpload struct {
	URL       string `json:"upload_url"`
	ObjectKey string `json:"object_key"`
	ExpiresIn int64  `json:"expires_in"`
}

var ErrObjectNotFound = errors.New("object not found")

type ObjectMetadata struct {
	SizeBytes   int64
	ContentType string
}

func New(cfg *config.Config) (*Client, error) {
	r2Endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.R2AccountID)

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.R2AccessKeyID, cfg.R2SecretAccessKey, ""),
		),
		awsconfig.WithRegion("auto"),
	)
	if err != nil {
		return nil, fmt.Errorf("r2 config error: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(r2Endpoint)
		options.UsePathStyle = true
	})

	return &Client{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		bucket:        cfg.R2Bucket,
		expiresIn:     cfg.PresignTTL(),
	}, nil
}

func (c *Client) BuildPaymentProofObjectKey(loanID, contentType string) (string, error) {
	ext, err := extensionForContentType(contentType)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("loans/%s/proofs/%s.%s", loanID, uuid.NewString(), ext), nil
}

func (c *Client) PresignUpload(ctx context.Context, objectKey, contentType string) (string, error) {
	result, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(objectKey),
		ContentType: aws.String(contentType),
	}, func(options *s3.PresignOptions) {
		options.Expires = c.PresignDuration()
	})
	if err != nil {
		return "", fmt.Errorf("presign put failed: %w", err)
	}
	return result.URL, nil
}

func (c *Client) PresignDownload(ctx context.Context, objectKey string) (string, error) {
	result, err := c.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(objectKey),
	}, func(options *s3.PresignOptions) {
		options.Expires = c.PresignDuration()
	})
	if err != nil {
		return "", fmt.Errorf("presign get failed: %w", err)
	}
	return result.URL, nil
}

func (c *Client) HeadObject(ctx context.Context, objectKey string) (*ObjectMetadata, error) {
	out, err := c.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(objectKey),
	})
	if err == nil {
		return &ObjectMetadata{
			SizeBytes:   aws.ToInt64(out.ContentLength),
			ContentType: aws.ToString(out.ContentType),
		}, nil
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		if code := apiErr.ErrorCode(); code == "NotFound" || code == "NoSuchKey" {
			return nil, ErrObjectNotFound
		}
	}
	return nil, fmt.Errorf("head object failed: %w", err)
}

func (c *Client) Duration() int64 {
	return int64(c.expiresIn.Seconds())
}

func (c *Client) PresignDuration() time.Duration {
	return c.expiresIn
}

func extensionForContentType(contentType string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/jpeg", "image/jpg":
		return "jpg", nil
	case "image/png":
		return "png", nil
	case "image/webp":
		return "webp", nil
	case "application/pdf":
		return "pdf", nil
	default:
		return "", fmt.Errorf("unsupported content type")
	}
}
