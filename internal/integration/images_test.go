//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// doUploadAs posts a multipart image upload as a specific tenant/user.
func doUploadAs(t *testing.T, tid, uid, jobID, roomID, contentType string, data []byte) *http.Response {
	t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	fileHeader := textproto.MIMEHeader{}
	fileHeader.Set("Content-Disposition", `form-data; name="file"; filename="photo.jpg"`)
	fileHeader.Set("Content-Type", contentType)
	part, err := w.CreatePart(fileHeader)
	require.NoError(t, err)
	_, err = part.Write(data)
	require.NoError(t, err)

	require.NoError(t, w.WriteField("room_id", roomID))
	require.NoError(t, w.Close())

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v1/jobs/"+jobID+"/images", &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Test-Tenant-ID", tid)
	req.Header.Set("X-Test-User-ID", uid)
	req.Header.Set("X-Test-Clerk-User-ID", "user_"+tid)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func TestImages(t *testing.T) {
	// Fake JPEG payload — the server trusts the multipart Content-Type header
	// and does not sniff bytes.
	jpegBytes := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}

	jobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Photo",
		"insured_last_name":  "Owner",
	})

	var imageID string

	t.Run("GET /jobs/:id/images returns empty list", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var images []json.RawMessage
		readJSON(t, resp, &images)
		assert.Len(t, images, 0)
	})

	t.Run("POST /jobs/:id/images uploads an image", func(t *testing.T) {
		resp := doUploadAs(t, tenantID, userID, jobID, "room-1", "image/jpeg", jpegBytes)
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		var img map[string]interface{}
		readJSON(t, resp, &img)

		id, ok := img["id"].(string)
		require.True(t, ok, "id should be a string")
		require.NotEmpty(t, id)
		imageID = id

		assert.Equal(t, "room-1", img["room_id"])
		assert.Equal(t, "image/jpeg", img["content_type"])
		assert.NotEmpty(t, img["url"])
		assert.NotEmpty(t, img["created_at"])
	})

	t.Run("GET /jobs/:id/images returns the record with a fetchable URL", func(t *testing.T) {
		require.NotEmpty(t, imageID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var images []map[string]interface{}
		readJSON(t, resp, &images)
		require.Len(t, images, 1)
		assert.Equal(t, imageID, images[0]["id"])
		assert.Equal(t, "room-1", images[0]["room_id"])

		url, ok := images[0]["url"].(string)
		require.True(t, ok, "url should be a string")
		require.NotEmpty(t, url)

		// Download from the presigned URL and check the bytes round-trip.
		dl, err := http.Get(url)
		require.NoError(t, err)
		defer dl.Body.Close()
		require.Equal(t, http.StatusOK, dl.StatusCode)
		got, err := io.ReadAll(dl.Body)
		require.NoError(t, err)
		assert.Equal(t, jpegBytes, got)
	})

	t.Run("POST /jobs/:id/images with bad content type returns 400", func(t *testing.T) {
		resp := doUploadAs(t, tenantID, userID, jobID, "room-1", "application/pdf", []byte("%PDF-1.4"))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("POST /jobs/:id/images with empty room_id returns 400", func(t *testing.T) {
		resp := doUploadAs(t, tenantID, userID, jobID, "", "image/jpeg", jpegBytes)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("upload to another tenant's job returns 404", func(t *testing.T) {
		ctx := context.Background()
		otherTenant, err := testQueries.UpsertTenant(ctx, &store.UpsertTenantParams{
			ClerkOrgID: "org_images_b",
			Name:       "Images Tenant B",
		})
		require.NoError(t, err)
		otherUser, err := testQueries.UpsertUser(ctx, &store.UpsertUserParams{
			TenantID:    otherTenant.ID,
			ClerkUserID: "user_images_b",
			Email:       "b@images.test",
			Name:        "User B",
		})
		require.NoError(t, err)

		resp := doUploadAs(t, pgUUIDToString(otherTenant.ID), pgUUIDToString(otherUser.ID),
			jobID, "room-1", "image/jpeg", jpegBytes)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)

		// The other tenant also cannot delete tenant A's image.
		delResp := doRequestAs(t, pgUUIDToString(otherTenant.ID), pgUUIDToString(otherUser.ID),
			http.MethodDelete, "/api/v1/images/"+imageID, nil)
		defer delResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, delResp.StatusCode)
	})

	t.Run("DELETE /images/:id removes the image", func(t *testing.T) {
		require.NotEmpty(t, imageID)

		resp := doRequest(t, http.MethodDelete, "/api/v1/images/"+imageID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("GET /jobs/:id/images returns empty list after delete", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var images []json.RawMessage
		readJSON(t, resp, &images)
		assert.Len(t, images, 0)
	})

	t.Run("DELETE /images/:id returns 404 for an already-deleted image", func(t *testing.T) {
		require.NotEmpty(t, imageID)

		resp := doRequest(t, http.MethodDelete, "/api/v1/images/"+imageID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
