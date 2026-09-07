// Package objectstore wraps an S3-compatible object store (Cloudflare R2 in prod,
// MinIO in integration tests).
package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

var ErrObjectNotFound = errors.New("object not found")

type ObjectMetadata struct {
	ContentType   string
	ContentLength int64
}

type Client struct {
	s3      *s3.Client
	presign *s3.PresignClient
	bucket  string
}

type Config struct {
	Endpoint        string // e.g. https://<account-id>.r2.cloudflarestorage.com
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	UsePathStyle    bool // required for MinIO; R2 works with virtual-hosted style
}

func NewClient(cfg Config) *Client {
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(cfg.Endpoint),
		Region:       "auto",
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		UsePathStyle: cfg.UsePathStyle,
	})
	return &Client{
		s3:      client,
		presign: s3.NewPresignClient(client),
		bucket:  cfg.Bucket,
	}
}

func (c *Client) Upload(ctx context.Context, key string, body []byte, contentType string) error {
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	_, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}

// Copy creates a server-side copy at destinationKey. It is used to finalize
// direct uploads into a key that was never exposed by a writable signed URL.
func (c *Client) Copy(ctx context.Context, sourceKey, destinationKey string) error {
	copySource := url.PathEscape(c.bucket + "/" + sourceKey)
	_, err := c.s3.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(c.bucket),
		CopySource: aws.String(copySource),
		Key:        aws.String(destinationKey),
	})
	if err != nil {
		return fmt.Errorf("copy object %s to %s: %w", sourceKey, destinationKey, err)
	}
	return nil
}

func (c *Client) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error) {
	req, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("presign object %s: %w", key, err)
	}
	return req.URL, nil
}

// PresignDownload mints a download URL whose response advertises the
// user-facing filename while remaining displayable inline in system PDF
// previews.
func (c *Client) PresignDownload(
	ctx context.Context,
	key string,
	filename string,
	ttl time.Duration,
) (string, error) {
	disposition := mime.FormatMediaType("inline", map[string]string{"filename": filename})
	req, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket:                     aws.String(c.bucket),
		Key:                        aws.String(key),
		ResponseContentDisposition: aws.String(disposition),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("presign object %s: %w", key, err)
	}
	return req.URL, nil
}

// Get returns the object's body for streaming. The caller MUST close the
// returned ReadCloser. A missing key is normalized to ErrObjectNotFound.
func (c *Client) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	result, err := c.s3.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var responseErr *smithyhttp.ResponseError
		if errors.As(err, &responseErr) && responseErr.HTTPStatusCode() == 404 {
			return nil, fmt.Errorf("%w: %s", ErrObjectNotFound, key)
		}
		return nil, fmt.Errorf("get object %s: %w", key, err)
	}
	return result.Body, nil
}

// PresignPut returns a URL and the exact headers that the client must use for a
// direct upload. Content-Type and Content-Length are included in the signed
// request so changing either value invalidates the signature.
func (c *Client) PresignPut(ctx context.Context, key, contentType string, contentLength int64, ttl time.Duration) (string, map[string]string, error) {
	req, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(contentLength),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", nil, fmt.Errorf("presign put object %s: %w", key, err)
	}

	headers := make(map[string]string, len(req.SignedHeader)+2)
	for name, values := range req.SignedHeader {
		if strings.EqualFold(name, "host") || len(values) == 0 {
			continue
		}
		headers[name] = strings.Join(values, ",")
	}
	// Keep these keys stable for non-AWS HTTP clients even if the SDK omits a
	// transport-managed header from SignedHeader.
	headers["Content-Type"] = contentType
	headers["Content-Length"] = strconv.FormatInt(contentLength, 10)

	return req.URL, headers, nil
}

// Head returns the stored object's content type and size without downloading
// its body. A missing key is normalized to ErrObjectNotFound.
func (c *Client) Head(ctx context.Context, key string) (*ObjectMetadata, error) {
	result, err := c.s3.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// HeadObject may return an unmodeled S3 error. Smithy's ResponseError is
		// the AWS SDK transport error and reliably exposes its HTTP status.
		var responseErr *smithyhttp.ResponseError
		if errors.As(err, &responseErr) && responseErr.HTTPStatusCode() == 404 {
			return nil, fmt.Errorf("%w: %s", ErrObjectNotFound, key)
		}
		return nil, fmt.Errorf("head object %s: %w", key, err)
	}

	return &ObjectMetadata{
		ContentType:   aws.ToString(result.ContentType),
		ContentLength: aws.ToInt64(result.ContentLength),
	}, nil
}
