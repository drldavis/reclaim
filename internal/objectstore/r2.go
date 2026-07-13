// Package objectstore wraps an S3-compatible object store (Cloudflare R2 in prod,
// MinIO in integration tests).
package objectstore

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Client struct {
	s3      *s3.Client
	presign *s3.PresignClient
	bucket  string

	// presignCache memoizes presigned GET URLs by object key. Presigned URLs
	// embed a signing timestamp, so a fresh signature every call yields a new
	// URL each time — which defeats client-side caching (e.g. React Native's
	// Image, keyed by URL, re-downloads the whole grid on every refetch). We
	// reuse a URL for half its TTL so callers within that window get a stable,
	// still-comfortably-valid link.
	presignMu    sync.Mutex
	presignCache map[string]presignEntry
}

type presignEntry struct {
	url       string
	reuseTill time.Time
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
		s3:           client,
		presign:      s3.NewPresignClient(client),
		bucket:       cfg.Bucket,
		presignCache: make(map[string]presignEntry),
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
	// Drop any memoized URL so a deleted object can't be handed out again.
	c.presignMu.Lock()
	delete(c.presignCache, key)
	c.presignMu.Unlock()
	return nil
}

func (c *Client) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error) {
	now := time.Now()

	c.presignMu.Lock()
	if e, ok := c.presignCache[key]; ok && now.Before(e.reuseTill) {
		url := e.url
		c.presignMu.Unlock()
		return url, nil
	}
	c.presignMu.Unlock()

	req, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("presign object %s: %w", key, err)
	}

	// Reuse for half the TTL so any URL we return still has at least half its
	// lifetime remaining, comfortably covering a download-then-view flow.
	c.presignMu.Lock()
	c.presignCache[key] = presignEntry{url: req.URL, reuseTill: now.Add(ttl / 2)}
	c.presignMu.Unlock()

	return req.URL, nil
}
