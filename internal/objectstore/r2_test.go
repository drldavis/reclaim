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
