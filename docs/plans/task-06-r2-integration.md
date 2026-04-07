# Plan: Task 6 — R2 Integration — Presigned URLs and Photo Flow

## Context
By the time this task runs, the Go API scaffold (task 3), database migrations (task 4), and sqlc store (task 5) are all in place. The `photos` table exists, and the store layer has typed methods for inserting an unconfirmed photo, confirming it, deleting it, and listing confirmed photos by task ID. This task wires up the Cloudflare R2 client and implements the three photo endpoints that sit on top of it.

R2 is S3-compatible. We use `github.com/aws/aws-sdk-go-v2` with a custom endpoint resolver pointing at `https://{R2_ACCOUNT_ID}.r2.cloudflarestorage.com`. Presigned PUT URLs are generated server-side and expire in 15 minutes; the client PUTs the binary directly to R2 and then calls the confirm endpoint.

---

## Dependencies to Install

```
go get github.com/aws/aws-sdk-go-v2/aws
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/credentials
go get github.com/aws/aws-sdk-go-v2/service/s3
go get github.com/aws/aws-sdk-go-v2/service/s3/s3manager
```

Only `aws`, `config`, `credentials`, and `service/s3` are needed — `s3manager` can be omitted if multipart upload is out of scope for MVP.

---

## R2 Client Package — `internal/r2/`

### `internal/r2/r2.go`
Owns client construction and the two operations the rest of the app needs: generate a presigned PUT URL and delete an object.

```go
package r2

import (
    "context"
    "fmt"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/credentials"
    "github.com/aws/aws-sdk-go-v2/service/s3"
)

const presignExpiry = 15 * time.Minute

type Config struct {
    AccountID       string
    AccessKeyID     string
    SecretAccessKey string
    BucketName      string
}

type Client struct {
    s3       *s3.Client
    presign  *s3.PresignClient
    bucket   string
}

func New(cfg Config) *Client {
    endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)

    s3Client := s3.New(s3.Options{
        BaseEndpoint: aws.String(endpoint),
        Region:       "auto",
        Credentials:  credentials.NewStaticCredentialsProvider(
            cfg.AccessKeyID,
            cfg.SecretAccessKey,
            "",
        ),
    })

    return &Client{
        s3:      s3Client,
        presign: s3.NewPresignClient(s3Client),
        bucket:  cfg.BucketName,
    }
}

// PresignPut returns a presigned PUT URL for the given object key.
func (c *Client) PresignPut(ctx context.Context, key string) (string, error) {
    req, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    }, s3.WithPresignExpires(presignExpiry))
    if err != nil {
        return "", fmt.Errorf("r2: presign put %q: %w", key, err)
    }
    return req.URL, nil
}

// Delete removes an object from R2. A missing object is not treated as an error.
func (c *Client) Delete(ctx context.Context, key string) error {
    _, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return fmt.Errorf("r2: delete %q: %w", key, err)
    }
    return nil
}
```

### Object Key Format
```
photos/{tenant_id}/{task_id}/{photo_id}
```

Constructed in the service layer at the time the `photos` row is inserted, before the presign call.

---

## Config Wiring — `cmd/api/main.go`

Read R2 env vars alongside the existing config and construct the client once at startup:

```go
r2Cfg := r2.Config{
    AccountID:       mustEnv("R2_ACCOUNT_ID"),
    AccessKeyID:     mustEnv("R2_ACCESS_KEY_ID"),
    SecretAccessKey: mustEnv("R2_SECRET_ACCESS_KEY"),
    BucketName:      mustEnv("R2_BUCKET_NAME"),
}
r2Client := r2.New(r2Cfg)
```

Pass `r2Client` into the photo service constructor. No other package touches `r2` directly.

---

## Service Layer — `internal/service/photo.go`

Owns all business logic for the three photo endpoints. Receives `*store.Queries` and `*r2.Client` as constructor dependencies.

### `RequestPresignedUpload(ctx, tenantID, taskID, userID) → (photoID, uploadURL, error)`
1. Verify the task belongs to the tenant (join `tasks → jobs → tenant_id`). Return `ErrNotFound` if not.
2. Generate a new UUID for `photo_id`.
3. Build the object key: `photos/{tenant_id}/{task_id}/{photo_id}`.
4. Call `store.InsertPhoto` with `confirmed=false` and the object key.
5. Call `r2Client.PresignPut(ctx, key)` to get the upload URL.
6. Return `(photo_id, upload_url)`.

### `ConfirmPhoto(ctx, tenantID, photoID) → error`
1. Fetch the photo row; join through `tasks → jobs` to confirm `tenant_id` matches. Return `ErrNotFound` if not found or wrong tenant.
2. Call `store.ConfirmPhoto(photoID)`.

### `DeletePhoto(ctx, tenantID, photoID) → error`
1. Fetch the photo row with its parent task's `signed_off_at` and `jobs.tenant_id`. Return `ErrNotFound` if not found or wrong tenant.
2. If the task has a non-null `signed_off_at`, return `ErrForbidden`.
3. Call `store.DeletePhoto(photoID)` — delete the DB row first.
4. Call `r2Client.Delete(ctx, photo.R2ObjectKey)`. If this fails, log the error at `WARN` level but do **not** return an error to the caller. The DB row is the source of truth; stale R2 objects can be cleaned up later.

---

## Handler Layer — `internal/handler/photo.go`

Follows the same handler conventions established in task 3. Each handler extracts `tenantID` and `userID` from request context (set by auth middleware), delegates to the service, and maps errors to HTTP status codes.

### Error mapping
| Service error | HTTP status |
|---|---|
| `ErrNotFound` | 404 |
| `ErrForbidden` | 403 |
| any other error | 500 |

### `POST /tasks/{id}/photos`
```
Request:  no body required
Response: 201 { "photo_id": "...", "upload_url": "..." }
```
Calls `photoService.RequestPresignedUpload(ctx, tenantID, taskID, userID)`.

### `POST /photos/{id}/confirm`
```
Request:  no body required
Response: 200 {}
```
Calls `photoService.ConfirmPhoto(ctx, tenantID, photoID)`.

### `DELETE /photos/{id}`
```
Response: 204 No Content
```
Calls `photoService.DeletePhoto(ctx, tenantID, photoID)`.

---

## Store Queries Required — `db/queries/photos.sql`

The service layer relies on these sqlc queries (to be present from task 5, repeated here for clarity):

```sql
-- name: InsertPhoto :one
INSERT INTO photos (id, task_id, uploaded_by, r2_object_key, confirmed)
VALUES ($1, $2, $3, $4, false)
RETURNING *;

-- name: ConfirmPhoto :exec
UPDATE photos SET confirmed = true WHERE id = $1;

-- name: DeletePhoto :exec
DELETE FROM photos WHERE id = $1;

-- name: GetPhotoWithTenantScope :one
SELECT p.*, t.signed_off_at, j.tenant_id
FROM photos p
JOIN tasks t ON t.id = p.task_id
JOIN jobs j ON j.id = t.job_id
WHERE p.id = $1;

-- name: ListConfirmedPhotosByTask :many
SELECT * FROM photos
WHERE task_id = $1 AND confirmed = true
ORDER BY created_at ASC;
```

The `GetPhotoWithTenantScope` query is the key one — it provides everything the service needs for the confirm and delete authorization checks in a single round trip.

---

## Task Detail Integration

The existing task detail handler (`GET /tasks/{id}`) must be updated to use `ListConfirmedPhotosByTask` instead of listing all photos. Unconfirmed photos must not appear in this response. This is a one-line query change in the service layer — no handler changes needed.

---

## Route Registration

Add to the router in `cmd/api/main.go` (or wherever routes are registered):

```go
r.Post("/tasks/{id}/photos", photoHandler.RequestUpload)
r.Post("/photos/{id}/confirm", photoHandler.Confirm)
r.Delete("/photos/{id}", photoHandler.Delete)
```

All three routes are behind the existing auth middleware.

---

## Verification
- [ ] `go build ./...` succeeds after adding the AWS SDK dependencies
- [ ] `POST /tasks/{id}/photos` returns `photo_id` and a presigned `upload_url`
- [ ] `curl -X PUT <upload_url> --data-binary @test.jpg` succeeds (HTTP 200 from R2)
- [ ] `POST /photos/{id}/confirm` returns 200 and the photo appears in `GET /tasks/{id}`
- [ ] An unconfirmed photo does **not** appear in `GET /tasks/{id}`
- [ ] `DELETE /photos/{id}` returns 204 and the object is gone from R2
- [ ] `DELETE /photos/{id}` on a signed-off task returns 403
- [ ] `POST /photos/{id}/confirm` with a photo belonging to a different tenant returns 404
- [ ] `DELETE /photos/{id}` with a photo belonging to a different tenant returns 404
- [ ] If R2 deletion fails during `DELETE /photos/{id}`, the DB row is still deleted and the handler returns 204 (error logged at WARN)
