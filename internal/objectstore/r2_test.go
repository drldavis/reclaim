package objectstore

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPresignPutSignsAndReturnsExactUploadHeaders(t *testing.T) {
	client := NewClient(Config{
		Endpoint:        "https://example.r2.cloudflarestorage.com",
		AccessKeyID:     "test-access-key",
		SecretAccessKey: "test-secret-key",
		Bucket:          "test-bucket",
	})

	uploadURL, headers, err := client.PresignPut(
		context.Background(), "images/test/image.jpg", "image/jpeg", 123, 15*time.Minute,
	)
	require.NoError(t, err)
	assert.Equal(t, "image/jpeg", headers["Content-Type"])
	assert.Equal(t, "123", headers["Content-Length"])

	parsed, err := url.Parse(uploadURL)
	require.NoError(t, err)
	signedHeaders := strings.Split(parsed.Query().Get("X-Amz-SignedHeaders"), ";")
	assert.Contains(t, signedHeaders, "content-length")
	assert.Contains(t, signedHeaders, "content-type")
}

func TestPresignDownloadIncludesAuthoritativeFilename(t *testing.T) {
	client := NewClient(Config{
		Endpoint:        "https://example.r2.cloudflarestorage.com",
		AccessKeyID:     "test-access-key",
		SecretAccessKey: "test-secret-key",
		Bucket:          "test-bucket",
	})

	downloadURL, err := client.PresignDownload(
		context.Background(),
		"job-reports/tenant/job/report.pdf",
		"Ada-Lovelace-job-report.pdf",
		15*time.Minute,
	)
	require.NoError(t, err)

	parsed, err := url.Parse(downloadURL)
	require.NoError(t, err)
	assert.Equal(
		t,
		`inline; filename=Ada-Lovelace-job-report.pdf`,
		parsed.Query().Get("response-content-disposition"),
	)
}
