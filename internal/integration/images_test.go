//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maxImageBytes = 15 * 1024 * 1024

type imagePresignResponse struct {
	ImageID       string            `json:"image_id"`
	UploadURL     string            `json:"upload_url"`
	UploadHeaders map[string]string `json:"upload_headers"`
}

type confirmedImageUpload struct {
	storedImage *store.Image
	createdAt   time.Time
}

func doPresignAs(t *testing.T, tenantID, userID, jobID, roomID, contentType string, contentLength int64) *http.Response {
	t.Helper()
	return doRequestAs(t, tenantID, userID, http.MethodPost, "/api/v1/jobs/"+jobID+"/images/presign", map[string]interface{}{
		"room_id":        roomID,
		"content_type":   contentType,
		"content_length": contentLength,
	})
}

func mustPresignAs(t *testing.T, tenantID, userID, jobID, roomID, contentType string, contentLength int64) imagePresignResponse {
	t.Helper()
	resp := doPresignAs(t, tenantID, userID, jobID, roomID, contentType, contentLength)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var result imagePresignResponse
	readJSON(t, resp, &result)
	require.NotEmpty(t, result.ImageID)
	require.NotEmpty(t, result.UploadURL)
	require.Equal(t, contentType, result.UploadHeaders["Content-Type"])
	require.Equal(t, strconv.FormatInt(contentLength, 10), result.UploadHeaders["Content-Length"])
	return result
}

func mustPresign(t *testing.T, jobID, roomID, contentType string, contentLength int64) imagePresignResponse {
	t.Helper()
	return mustPresignAs(t, tenantID, userID, jobID, roomID, contentType, contentLength)
}

// putPresigned uploads directly to MinIO. It deliberately adds no API auth
// headers. Overrides allow signature rejection tests to alter a signed header.
func putPresigned(t *testing.T, presign imagePresignResponse, data []byte, overrides map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, presign.UploadURL, bytes.NewReader(data))
	require.NoError(t, err)

	headers := make(map[string]string, len(presign.UploadHeaders)+len(overrides))
	for name, value := range presign.UploadHeaders {
		headers[http.CanonicalHeaderKey(name)] = value
	}
	for name, value := range overrides {
		headers[http.CanonicalHeaderKey(name)] = value
	}
	for name, value := range headers {
		if strings.EqualFold(name, "Content-Length") {
			length, err := strconv.ParseInt(value, 10, 64)
			require.NoError(t, err)
			req.ContentLength = length
			continue
		}
		req.Header.Set(name, value)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func confirmImageAs(t *testing.T, tenantID, userID, jobID, imageID string) *http.Response {
	t.Helper()
	return doRequestAs(t, tenantID, userID, http.MethodPost,
		"/api/v1/jobs/"+jobID+"/images/"+imageID+"/confirm", nil)
}

func confirmImage(t *testing.T, jobID, imageID string) *http.Response {
	t.Helper()
	return confirmImageAs(t, tenantID, userID, jobID, imageID)
}

func getImageRow(t *testing.T, tenantID, imageID string) *store.Image {
	t.Helper()
	tenantUUID, err := pgUUIDFromString(tenantID)
	require.NoError(t, err)
	imageUUID, err := pgUUIDFromString(imageID)
	require.NoError(t, err)
	img, err := testQueries.GetImage(context.Background(), &store.GetImageParams{
		ID: imageUUID, TenantID: tenantUUID,
	})
	require.NoError(t, err)
	return img
}

func putObjectDirect(t *testing.T, key, contentType string, data []byte) {
	t.Helper()
	_, err := testS3.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:        aws.String(testObjectBucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(int64(len(data))),
	})
	require.NoError(t, err)
}

func cleanupPendingImage(t *testing.T, imageID string) {
	t.Helper()
	img := getImageRow(t, tenantID, imageID)
	_, err := testS3.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(testObjectBucket), Key: aws.String(img.ObjectKey),
	})
	require.NoError(t, err)
	rows, err := testQueries.DeletePendingImage(context.Background(), &store.DeletePendingImageParams{
		ID: img.ID, TenantID: img.TenantID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), rows)
}

func appendImageTestRoom(t *testing.T, jobID, name string) string {
	t.Helper()
	resp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
		"room": map[string]string{"name": name},
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var job struct {
		Rooms []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"rooms"`
	}
	readJSON(t, resp, &job)
	require.NotEmpty(t, job.Rooms)
	return job.Rooms[len(job.Rooms)-1].ID
}

func uploadAndConfirmImage(
	t *testing.T,
	jobID string,
	roomID string,
	contentType string,
	data []byte,
) confirmedImageUpload {
	t.Helper()
	presign := mustPresign(t, jobID, roomID, contentType, int64(len(data)))
	upload := putPresigned(t, presign, data, nil)
	defer upload.Body.Close()
	require.Equal(t, http.StatusOK, upload.StatusCode)
	confirm := confirmImage(t, jobID, presign.ImageID)
	defer confirm.Body.Close()
	require.Equal(t, http.StatusOK, confirm.StatusCode)
	var confirmed struct {
		CreatedAt time.Time `json:"created_at"`
	}
	readJSON(t, confirm, &confirmed)
	require.False(t, confirmed.CreatedAt.IsZero())
	return confirmedImageUpload{
		storedImage: getImageRow(t, tenantID, presign.ImageID),
		createdAt:   confirmed.CreatedAt,
	}
}

func TestImages(t *testing.T) {
	jpegBytes := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}

	jobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Photo",
		"insured_last_name":  "Owner",
	})
	jobRoomID := appendImageTestRoom(t, jobID, "Photo Room")
	otherJobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
		"insured_first_name": "Other",
		"insured_last_name":  "Job",
	})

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
	otherTenantID := pgUUIDToString(otherTenant.ID)
	otherUserID := pgUUIDToString(otherUser.ID)

	t.Run("presign validates the request", func(t *testing.T) {
		tests := []struct {
			name          string
			roomID        string
			contentType   string
			contentLength int64
		}{
			{name: "unsupported content type", roomID: "room-1", contentType: "application/pdf", contentLength: 10},
			{name: "empty room", roomID: "", contentType: "image/jpeg", contentLength: 10},
			{name: "whitespace room", roomID: " \t ", contentType: "image/jpeg", contentLength: 10},
			{name: "zero length", roomID: "room-1", contentType: "image/jpeg", contentLength: 0},
			{name: "oversized", roomID: "room-1", contentType: "image/jpeg", contentLength: maxImageBytes + 1},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				resp := doPresignAs(t, tenantID, userID, jobID, tt.roomID, tt.contentType, tt.contentLength)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
			})
		}
	})

	t.Run("presign rejects a job from another tenant", func(t *testing.T) {
		resp := doPresignAs(t, otherTenantID, otherUserID, jobID, jobRoomID, "image/jpeg", int64(len(jpegBytes)))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("presign rejects a nonexistent job", func(t *testing.T) {
		resp := doPresignAs(t, tenantID, userID, "00000000-0000-0000-0000-000000000001",
			jobRoomID, "image/jpeg", int64(len(jpegBytes)))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("presign rejects a room not owned by the job", func(t *testing.T) {
		resp := doPresignAs(t, tenantID, userID, jobID,
			"job", "image/jpeg", int64(len(jpegBytes)))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("incorrect signed PUT headers are rejected", func(t *testing.T) {
		t.Run("content type", func(t *testing.T) {
			presign := mustPresign(t, jobID, jobRoomID, "image/jpeg", int64(len(jpegBytes)))
			resp := putPresigned(t, presign, jpegBytes, map[string]string{"Content-Type": "image/png"})
			defer resp.Body.Close()
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)

			confirm := confirmImage(t, jobID, presign.ImageID)
			defer confirm.Body.Close()
			assert.Equal(t, http.StatusConflict, confirm.StatusCode)
			cleanupPendingImage(t, presign.ImageID)
		})

		t.Run("content length", func(t *testing.T) {
			presign := mustPresign(t, jobID, jobRoomID, "image/jpeg", int64(len(jpegBytes)))
			shorter := jpegBytes[:len(jpegBytes)-1]
			resp := putPresigned(t, presign, shorter, map[string]string{
				"Content-Length": strconv.Itoa(len(shorter)),
			})
			defer resp.Body.Close()
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
			cleanupPendingImage(t, presign.ImageID)
		})
	})

	t.Run("confirm rejects object metadata mismatches", func(t *testing.T) {
		tests := []struct {
			name        string
			contentType string
			data        []byte
		}{
			{name: "content type", contentType: "image/png", data: jpegBytes},
			{name: "content length", contentType: "image/jpeg", data: append(append([]byte{}, jpegBytes...), 0x00)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				presign := mustPresign(t, jobID, jobRoomID, "image/jpeg", int64(len(jpegBytes)))
				img := getImageRow(t, tenantID, presign.ImageID)
				putObjectDirect(t, img.ObjectKey, tt.contentType, tt.data)

				resp := confirmImage(t, jobID, presign.ImageID)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusConflict, resp.StatusCode)
				cleanupPendingImage(t, presign.ImageID)
			})
		}
	})

	t.Run("presign upload confirm list download and delete", func(t *testing.T) {
		presign := mustPresign(t, jobID, jobRoomID, "image/jpeg", int64(len(jpegBytes)))
		img := getImageRow(t, tenantID, presign.ImageID)
		assert.Equal(t, "PENDING", img.UploadStatus)
		assert.Equal(t, int64(len(jpegBytes)), img.ExpectedSize.Int64)

		list := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer list.Body.Close()
		require.Equal(t, http.StatusOK, list.StatusCode)
		var images []json.RawMessage
		readJSON(t, list, &images)
		assert.Empty(t, images, "PENDING image must not be listed before upload")

		absent := confirmImage(t, jobID, presign.ImageID)
		defer absent.Body.Close()
		assert.Equal(t, http.StatusConflict, absent.StatusCode)

		upload := putPresigned(t, presign, jpegBytes, nil)
		defer upload.Body.Close()
		require.Equal(t, http.StatusOK, upload.StatusCode)

		listBeforeConfirm := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer listBeforeConfirm.Body.Close()
		require.Equal(t, http.StatusOK, listBeforeConfirm.StatusCode)
		images = nil
		readJSON(t, listBeforeConfirm, &images)
		assert.Empty(t, images, "uploaded PENDING image must remain hidden until confirmation")

		wrongJob := confirmImage(t, otherJobID, presign.ImageID)
		defer wrongJob.Body.Close()
		assert.Equal(t, http.StatusNotFound, wrongJob.StatusCode)

		crossTenant := confirmImageAs(t, otherTenantID, otherUserID, jobID, presign.ImageID)
		defer crossTenant.Body.Close()
		assert.Equal(t, http.StatusNotFound, crossTenant.StatusCode)

		confirm := confirmImage(t, jobID, presign.ImageID)
		defer confirm.Body.Close()
		require.Equal(t, http.StatusOK, confirm.StatusCode)
		var confirmed map[string]interface{}
		readJSON(t, confirm, &confirmed)
		assert.Equal(t, presign.ImageID, confirmed["id"])
		assert.Equal(t, jobRoomID, confirmed["room_id"])
		assert.Equal(t, "image/jpeg", confirmed["content_type"])
		assert.NotEmpty(t, confirmed["url"])
		assert.NotEmpty(t, confirmed["created_at"])

		confirmAgain := confirmImage(t, jobID, presign.ImageID)
		defer confirmAgain.Body.Close()
		require.Equal(t, http.StatusOK, confirmAgain.StatusCode)
		var confirmedAgain map[string]interface{}
		readJSON(t, confirmAgain, &confirmedAgain)
		assert.Equal(t, presign.ImageID, confirmedAgain["id"])

		// A still-valid direct-upload URL can only rewrite its staging key.
		// The confirmed image points at a server-copied immutable key.
		replayedBytes := []byte("XXXXXXXXXX")
		require.Len(t, replayedBytes, len(jpegBytes))
		replayedPut := putPresigned(t, presign, replayedBytes, nil)
		defer replayedPut.Body.Close()
		require.Equal(t, http.StatusOK, replayedPut.StatusCode)
		storedAfterReplay := getImageRow(t, tenantID, presign.ImageID)
		assert.NotEqual(t, img.ObjectKey, storedAfterReplay.ObjectKey)

		listed := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer listed.Body.Close()
		require.Equal(t, http.StatusOK, listed.StatusCode)
		var completeImages []map[string]interface{}
		readJSON(t, listed, &completeImages)
		require.Len(t, completeImages, 1)
		assert.Equal(t, presign.ImageID, completeImages[0]["id"])

		downloadURL, ok := completeImages[0]["url"].(string)
		require.True(t, ok)
		download, err := http.Get(downloadURL)
		require.NoError(t, err)
		defer download.Body.Close()
		require.Equal(t, http.StatusOK, download.StatusCode)
		downloaded, err := io.ReadAll(download.Body)
		require.NoError(t, err)
		assert.Equal(t, jpegBytes, downloaded)

		otherDelete := doRequestAs(t, otherTenantID, otherUserID, http.MethodDelete,
			"/api/v1/images/"+presign.ImageID, nil)
		defer otherDelete.Body.Close()
		assert.Equal(t, http.StatusNotFound, otherDelete.StatusCode)

		deleted := doRequest(t, http.MethodDelete, "/api/v1/images/"+presign.ImageID, nil)
		defer deleted.Body.Close()
		require.Equal(t, http.StatusNoContent, deleted.StatusCode)

		_, err = testS3.HeadObject(context.Background(), &s3.HeadObjectInput{
			Bucket: aws.String(testObjectBucket), Key: aws.String(storedAfterReplay.ObjectKey),
		})
		assert.Error(t, err, "deleting a COMPLETE image must delete its object")

		empty := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/images", nil)
		defer empty.Body.Close()
		require.Equal(t, http.StatusOK, empty.StatusCode)
		images = nil
		readJSON(t, empty, &images)
		assert.Empty(t, images)

		deletedAgain := doRequest(t, http.MethodDelete, "/api/v1/images/"+presign.ImageID, nil)
		defer deletedAgain.Body.Close()
		assert.Equal(t, http.StatusNotFound, deletedAgain.StatusCode)
	})

	t.Run("reports photo counts and deletes room photos", func(t *testing.T) {
		exportJobID := mustCreate(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
			"insured_first_name": "Export",
			"insured_last_name":  "Owner",
		})
		kitchenID := appendImageTestRoom(t, exportJobID, "Kitchen")
		bathID := appendImageTestRoom(t, exportJobID, "Bath")
		lineItemID := mustCreate(t, http.MethodPost, "/api/v1/jobs/"+exportJobID+"/line-items", map[string]interface{}{
			"item_name": "Kitchen Scope",
			"item_data": map[string]interface{}{
				kitchenID: map[string]interface{}{"count": "10 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{}},
			},
		})
		require.NotEmpty(t, lineItemID)
		mustCreate(t, http.MethodPost, "/api/v1/jobs/"+exportJobID+"/line-items", map[string]interface{}{
			"item_name": "PPE",
		})

		kitchenBytes := []byte("kitchen jpeg bytes")
		kitchenImage := uploadAndConfirmImage(
			t, exportJobID, kitchenID, "image/jpeg", kitchenBytes,
		)
		uploadAndConfirmImage(t, exportJobID, bathID, "image/png", []byte("bath png bytes"))

		pending := mustPresign(
			t, exportJobID, bathID, "image/jpeg", int64(len(jpegBytes)),
		)

		status := doRequest(
			t,
			http.MethodGet,
			"/api/v1/jobs/"+exportJobID+"/job-report/status",
			nil,
		)
		defer status.Body.Close()
		require.Equal(t, http.StatusOK, status.StatusCode)
		var counts struct {
			PhotoCount   int64 `json:"photo_count"`
			PendingCount int64 `json:"pending_count"`
		}
		readJSON(t, status, &counts)
		assert.Equal(t, int64(2), counts.PhotoCount)
		assert.Equal(t, int64(1), counts.PendingCount)

		blockedGeneration := doRequest(
			t,
			http.MethodPost,
			"/api/v1/jobs/"+exportJobID+"/job-report",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer blockedGeneration.Body.Close()
		assert.Equal(t, http.StatusConflict, blockedGeneration.StatusCode)

		discardPending := doRequest(
			t, http.MethodDelete,
			"/api/v1/jobs/"+exportJobID+"/images/"+pending.ImageID+"/pending", nil,
		)
		defer discardPending.Body.Close()
		require.Equal(t, http.StatusNoContent, discardPending.StatusCode)

		unblockedStatus := doRequest(
			t,
			http.MethodGet,
			"/api/v1/jobs/"+exportJobID+"/job-report/status",
			nil,
		)
		defer unblockedStatus.Body.Close()
		require.Equal(t, http.StatusOK, unblockedStatus.StatusCode)
		readJSON(t, unblockedStatus, &counts)
		assert.Zero(t, counts.PendingCount)

		unblockedGeneration := doRequest(
			t,
			http.MethodPost,
			"/api/v1/jobs/"+exportJobID+"/job-report",
			map[string]interface{}{"time_zone": "UTC"},
		)
		defer unblockedGeneration.Body.Close()
		assert.Equal(t, http.StatusOK, unblockedGeneration.StatusCode)

		crossTenantStatus := doRequestAs(
			t,
			otherTenantID,
			otherUserID,
			http.MethodGet,
			"/api/v1/jobs/"+exportJobID+"/job-report/status",
			nil,
		)
		defer crossTenantStatus.Body.Close()
		assert.Equal(t, http.StatusNotFound, crossTenantStatus.StatusCode)

		deleteRoom := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+exportJobID, map[string]interface{}{
			"remove_room": map[string]string{"id": kitchenID},
		})
		defer deleteRoom.Body.Close()
		require.Equal(t, http.StatusOK, deleteRoom.StatusCode)

		_, err := testS3.HeadObject(context.Background(), &s3.HeadObjectInput{
			Bucket: aws.String(testObjectBucket),
			Key:    aws.String(kitchenImage.storedImage.ObjectKey),
		})
		assert.Error(t, err, "deleting a room must delete its image objects")

		remainingItems := doRequest(t, http.MethodGet, "/api/v1/jobs/"+exportJobID+"/line-items", nil)
		defer remainingItems.Body.Close()
		require.Equal(t, http.StatusOK, remainingItems.StatusCode)
		var items []map[string]interface{}
		readJSON(t, remainingItems, &items)
		require.Len(t, items, 1, "deleting a room must not remove unrelated empty line items")
		assert.Equal(t, "PPE", items[0]["item_name"])

		afterDelete := doRequest(
			t,
			http.MethodGet,
			"/api/v1/jobs/"+exportJobID+"/job-report/status",
			nil,
		)
		defer afterDelete.Body.Close()
		require.Equal(t, http.StatusOK, afterDelete.StatusCode)
		readJSON(t, afterDelete, &counts)
		assert.Equal(t, int64(1), counts.PhotoCount)
	})
}
