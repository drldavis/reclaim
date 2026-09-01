//go:build integration

package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscreds "github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/drldavis/reclaim/internal/gotenberg"
	"github.com/drldavis/reclaim/internal/handler"
	"github.com/drldavis/reclaim/internal/middleware"
	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/service"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/minio"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	baseURL          string
	tenantID         string
	userID           string
	testQueries      *store.Queries
	testS3           *s3.Client
	testObjectBucket string
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Start Postgres container
	container, err := postgres.Run(ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("reclaim_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start postgres container: %v\n", err)
		os.Exit(1)
	}
	defer container.Terminate(ctx)

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get connection string: %v\n", err)
		os.Exit(1)
	}

	// Run migrations
	migDB, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open db for migrations: %v\n", err)
		os.Exit(1)
	}
	driver, err := migratepostgres.WithInstance(migDB, &migratepostgres.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create migrate driver: %v\n", err)
		os.Exit(1)
	}
	mig, err := migrate.NewWithDatabaseInstance("file://"+migrationsDir(), "postgres", driver)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create migrator: %v\n", err)
		os.Exit(1)
	}
	if err := mig.Up(); err != nil && err != migrate.ErrNoChange {
		fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
		os.Exit(1)
	}
	migDB.Close()

	// Create pgx pool
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Seed tenant and user
	queries := store.New(pool)
	testQueries = queries
	tenant, err := queries.UpsertTenant(ctx, &store.UpsertTenantParams{
		ClerkOrgID: "org_integration_test",
		Name:       "Integration Test Org",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to seed tenant: %v\n", err)
		os.Exit(1)
	}
	user, err := queries.UpsertUser(ctx, &store.UpsertUserParams{
		TenantID:    tenant.ID,
		ClerkUserID: "user_integration_test",
		Email:       "test@example.com",
		Name:        "Test User",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to seed user: %v\n", err)
		os.Exit(1)
	}

	tenantID = pgUUIDToString(tenant.ID)
	userID = pgUUIDToString(user.ID)

	// Start Gotenberg container (real HTML→PDF rendering)
	gotenbergC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "gotenberg/gotenberg:8",
			ExposedPorts: []string{"3000/tcp"},
			WaitingFor:   wait.ForHTTP("/health").WithPort("3000/tcp").WithStartupTimeout(60 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start gotenberg container: %v\n", err)
		os.Exit(1)
	}
	defer gotenbergC.Terminate(ctx)
	gotenbergEndpoint, err := gotenbergC.PortEndpoint(ctx, "3000/tcp", "http")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get gotenberg endpoint: %v\n", err)
		os.Exit(1)
	}

	// Start MinIO container (S3-compatible stand-in for R2)
	minioC, err := minio.Run(ctx, "minio/minio:latest")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start minio container: %v\n", err)
		os.Exit(1)
	}
	defer minioC.Terminate(ctx)
	minioHost, err := minioC.ConnectionString(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get minio endpoint: %v\n", err)
		os.Exit(1)
	}
	minioEndpoint := "http://" + minioHost

	const testBucket = "reclaim-test"
	s3c := s3.New(s3.Options{
		BaseEndpoint: aws.String(minioEndpoint),
		Region:       "auto",
		Credentials:  awscreds.NewStaticCredentialsProvider(minioC.Username, minioC.Password, ""),
		UsePathStyle: true,
	})
	if _, err := s3c.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(testBucket)}); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create minio bucket: %v\n", err)
		os.Exit(1)
	}
	testS3 = s3c
	testObjectBucket = testBucket

	renderer := &capturingIntegrationPDFRenderer{delegate: gotenberg.NewClient(gotenbergEndpoint)}
	testPDFRenderer = renderer
	objects := objectstore.NewClient(objectstore.Config{
		Endpoint:        minioEndpoint,
		AccessKeyID:     minioC.Username,
		SecretAccessKey: minioC.Password,
		Bucket:          testBucket,
		UsePathStyle:    true,
	})

	// Build Echo app and start test server
	app := buildApp(queries, renderer, objects)
	ts := httptest.NewServer(app)
	defer ts.Close()
	baseURL = ts.URL

	os.Exit(m.Run())
}

func migrationsDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "db", "migrations")
}

type integrationPDFRenderer interface {
	service.PDFRenderer
	service.HumidityReadingsPDFRenderer
}

func buildApp(queries *store.Queries, renderer integrationPDFRenderer, objects *objectstore.Client) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	e.GET("/health", handler.Health)

	api := e.Group("/api/v1")
	api.Use(testAuthMiddleware())

	userH := handler.NewUserHandler(service.NewUserService(queries))
	api.GET("/me", userH.GetMe)
	api.PATCH("/me", userH.UpdateMe)

	jobH := handler.NewJobHandler(service.NewJobService(queries, objects))
	api.GET("/jobs", jobH.List)
	api.POST("/jobs", jobH.Create)
	api.GET("/jobs/:id", jobH.Get)
	api.PATCH("/jobs/:id", jobH.Update)
	api.PUT("/jobs/:jobId/water-category", jobH.UpdateWaterCategory)
	api.DELETE("/jobs/:id", jobH.Delete)

	humidityReadingsH := handler.NewHumidityReadingsHandler(service.NewHumidityReadingsService(queries, time.Now))
	api.GET("/jobs/:jobId/humidity-readings", humidityReadingsH.Get)
	api.POST("/jobs/:jobId/humidity-readings", humidityReadingsH.CreateReading)
	api.PUT("/jobs/:jobId/humidity-readings/:readingId", humidityReadingsH.ReplaceReading)
	api.DELETE("/jobs/:jobId/humidity-readings/:readingId", humidityReadingsH.DeleteReading)

	liH := handler.NewLineItemHandler(service.NewLineItemService(queries))
	api.GET("/jobs/:id/line-items", liH.List)
	api.POST("/jobs/:id/line-items", liH.Create)
	api.PUT("/line-items/:id/values/:roomId", liH.UpdateValue)
	api.DELETE("/line-items/:id", liH.Delete)

	pdfH := handler.NewPDFHandler(service.NewPDFService(queries, renderer, objects))
	api.POST("/jobs/:id/pdf", pdfH.Generate)
	api.GET("/jobs/:id/pdf", pdfH.GetURL)

	humidityReadingsPDFH := handler.NewHumidityReadingsPDFHandler(
		service.NewHumidityReadingsPDFService(queries, renderer, objects, time.Now),
	)
	api.POST("/jobs/:jobId/humidity-readings/pdf", humidityReadingsPDFH.Generate)

	imageH := handler.NewImageHandler(service.NewImageService(queries, objects))
	api.POST("/jobs/:jobId/images/presign", imageH.Presign)
	api.POST("/jobs/:jobId/images/:imageId/confirm", imageH.Confirm)
	api.GET("/jobs/:jobId/images", imageH.List)
	api.GET("/jobs/:jobId/images/export-status", imageH.ExportStatus)
	api.GET("/jobs/:jobId/images.zip", imageH.ExportZip)
	api.DELETE("/images/:imageId", imageH.Delete)

	return e
}

func testAuthMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set(middleware.ContextKeyTenantID, c.Request().Header.Get("X-Test-Tenant-ID"))
			c.Set(middleware.ContextKeyUserID, c.Request().Header.Get("X-Test-User-ID"))
			c.Set(middleware.ContextKeyClerkUserID, c.Request().Header.Get("X-Test-Clerk-User-ID"))
			return next(c)
		}
	}
}

func pgUUIDFromString(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := id.Scan(s)
	return id, err
}

func pgUUIDToString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	b := id.Bytes
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}

// doRequestAs makes an HTTP request as a specific tenant/user.
func doRequestAs(t *testing.T, tid, uid, method, path string, body interface{}) *http.Response {
	t.Helper()
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL+path, reqBody)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Test-Tenant-ID", tid)
	req.Header.Set("X-Test-User-ID", uid)
	req.Header.Set("X-Test-Clerk-User-ID", "user_"+tid)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// doRawRequestAs sends literal request bytes for malformed or multi-value JSON
// cases that cannot be represented by doRequestAs.
func doRawRequestAs(
	t *testing.T,
	tid string,
	uid string,
	method string,
	path string,
	body []byte,
	contentType string,
) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, baseURL+path, bytes.NewReader(body))
	require.NoError(t, err)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("X-Test-Tenant-ID", tid)
	req.Header.Set("X-Test-User-ID", uid)
	req.Header.Set("X-Test-Clerk-User-ID", "user_"+tid)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// doRequest makes an HTTP request as the default integration test tenant.
func doRequest(t *testing.T, method, path string, body interface{}) *http.Response {
	t.Helper()
	return doRequestAs(t, tenantID, userID, method, path, body)
}

// readJSON reads the response body into the target value.
// Caller is responsible for closing resp.Body.
func readJSON(t *testing.T, resp *http.Response, v interface{}) {
	t.Helper()
	err := json.NewDecoder(resp.Body).Decode(v)
	require.NoError(t, err)
}

// --- Tests ---

func TestAPI(t *testing.T) {
	var jobID string
	var jobID2 string
	var lineItemID string

	// ---- Health ----

	t.Run("GET /health", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/health", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]string
		readJSON(t, resp, &body)
		assert.Equal(t, "ok", body["status"])
	})

	// ---- Me ----

	t.Run("GET /me returns seeded user", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/me", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.Equal(t, userID, me["id"])
		assert.Equal(t, "Test User", me["name"])
		assert.Equal(t, "test@example.com", me["email"])
		assert.Equal(t, "Integration Test Org", me["company"])
	})

	t.Run("PATCH /me updates name", func(t *testing.T) {
		resp := doRequest(t, http.MethodPatch, "/api/v1/me", map[string]interface{}{
			"name": "Updated User",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.Equal(t, "Updated User", me["name"])
		assert.Equal(t, "test@example.com", me["email"])
		assert.Equal(t, "Integration Test Org", me["company"])
	})

	t.Run("GET /me reflects updated name", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/me", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.Equal(t, "Updated User", me["name"])
	})

	t.Run("PATCH /me with empty name returns 400", func(t *testing.T) {
		resp := doRequest(t, http.MethodPatch, "/api/v1/me", map[string]interface{}{
			"name": "",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("UpsertUser does not overwrite name on re-auth", func(t *testing.T) {
		// Simulate the auth middleware re-upserting the user with empty name/email,
		// as happens on every authenticated request. The name set via PATCH /me must survive.
		tid, err := pgUUIDFromString(tenantID)
		require.NoError(t, err)
		_, err = testQueries.UpsertUser(context.Background(), &store.UpsertUserParams{
			TenantID:    tid,
			ClerkUserID: "user_integration_test",
			Email:       "",
			Name:        "",
		})
		require.NoError(t, err)

		resp := doRequest(t, http.MethodGet, "/api/v1/me", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var me map[string]interface{}
		readJSON(t, resp, &me)
		assert.Equal(t, "Updated User", me["name"])
		assert.Equal(t, "test@example.com", me["email"])
	})

	// ---- Jobs CRUD ----

	t.Run("GET /jobs returns empty list", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var jobs []json.RawMessage
		readJSON(t, resp, &jobs)
		assert.Len(t, jobs, 0)
	})

	t.Run("POST /jobs creates a job", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
			"insured_first_name": "John",
			"insured_last_name":  "Doe",
			"property_address":   "123 Main St",
			"date_of_loss":       "2025-06-15",
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)

		// Capture ID for later tests
		id, ok := job["id"].(string)
		require.True(t, ok, "id should be a string")
		require.NotEmpty(t, id)
		jobID = id

		assert.Equal(t, "active", job["status"])
		assert.Equal(t, "John", job["insured_first_name"])
		assert.Equal(t, "Doe", job["insured_last_name"])
		assert.Equal(t, "123 Main St", job["property_address"])
		assert.Equal(t, tenantID, job["tenant_id"])
		assert.Equal(t, userID, job["created_by"])
	})

	t.Run("GET /jobs/:id returns the created job", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)
		assert.Equal(t, jobID, job["id"])
		assert.Equal(t, "John", job["insured_first_name"])
		assert.Equal(t, "Doe", job["insured_last_name"])
		assert.Equal(t, "123 Main St", job["property_address"])
	})

	t.Run("GET /jobs returns list with one job", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var jobs []map[string]interface{}
		readJSON(t, resp, &jobs)
		require.Len(t, jobs, 1)
		assert.Equal(t, jobID, jobs[0]["id"])
	})

	t.Run("PATCH /jobs/:id updates fields", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"insured_first_name": "Jane",
			"insured_last_name":  "Doe",
			"claim_number":       "CLM-999",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)
		assert.Equal(t, "Jane", job["insured_first_name"])
		assert.Equal(t, "Doe", job["insured_last_name"])
		assert.Equal(t, "CLM-999", job["claim_number"])
		// property_address should be preserved (COALESCE)
		assert.Equal(t, "123 Main St", job["property_address"])
	})

	t.Run("PATCH /jobs/:id appends a room", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"room": map[string]string{"name": "Living Room"},
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)

		rooms, ok := job["rooms"].([]interface{})
		require.True(t, ok, "rooms should be an array")
		require.Len(t, rooms, 1)

		room := rooms[0].(map[string]interface{})
		assert.Equal(t, "Living Room", room["name"])
		assert.NotEmpty(t, room["id"])
	})

	t.Run("PATCH /jobs/:id appends a second room", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPatch, "/api/v1/jobs/"+jobID, map[string]interface{}{
			"room": map[string]string{"name": "Kitchen"},
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)

		rooms, ok := job["rooms"].([]interface{})
		require.True(t, ok, "rooms should be an array")
		assert.Len(t, rooms, 2)
	})

	t.Run("GET /jobs with pagination", func(t *testing.T) {
		// Create a second job for pagination test
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
			"insured_name": "Bob Smith",
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		var job2 map[string]interface{}
		readJSON(t, resp, &job2)
		jobID2 = job2["id"].(string)

		// Page 1
		resp1 := doRequest(t, http.MethodGet, "/api/v1/jobs?limit=1&offset=0", nil)
		defer resp1.Body.Close()
		assert.Equal(t, http.StatusOK, resp1.StatusCode)
		var page1 []map[string]interface{}
		readJSON(t, resp1, &page1)
		require.Len(t, page1, 1)

		// Page 2
		resp2 := doRequest(t, http.MethodGet, "/api/v1/jobs?limit=1&offset=1", nil)
		defer resp2.Body.Close()
		assert.Equal(t, http.StatusOK, resp2.StatusCode)
		var page2 []map[string]interface{}
		readJSON(t, resp2, &page2)
		require.Len(t, page2, 1)

		// Different jobs on each page
		assert.NotEqual(t, page1[0]["id"], page2[0]["id"])
	})

	// ---- Line Items CRUD ----

	t.Run("GET /jobs/:id/line-items returns empty list", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var items []json.RawMessage
		readJSON(t, resp, &items)
		assert.Len(t, items, 0)
	})

	t.Run("POST /jobs/:id/line-items creates a line item", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "Tear Out Drywall - SF",
			"item_data": map[string]interface{}{
				"room-1": map[string]interface{}{"count": "24 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{}},
			},
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		var item map[string]interface{}
		readJSON(t, resp, &item)

		id, ok := item["id"].(string)
		require.True(t, ok)
		require.NotEmpty(t, id)
		lineItemID = id

		assert.Equal(t, "Tear Out Drywall - SF", item["item_name"])
		assert.Equal(t, jobID, item["job_id"])
	})

	t.Run("POST /jobs/:id/line-items creates a second line item", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "Baseboard - LF",
			"item_data": map[string]interface{}{
				"room-1": map[string]interface{}{"count": "12 LF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{}},
			},
		})
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("GET /jobs/:id/line-items returns two items", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var items []map[string]interface{}
		readJSON(t, resp, &items)
		assert.Len(t, items, 2)
	})

	t.Run("PUT /line-items/:id/values/:roomId replaces one room value", func(t *testing.T) {
		require.NotEmpty(t, lineItemID)

		resp := doRequest(t, http.MethodPut, "/api/v1/line-items/"+lineItemID+"/values/room-2", map[string]interface{}{
			"count":      "36 SF",
			"booleans":   map[string]interface{}{"After Hours": true},
			"selections": map[string]interface{}{"Detach/Reset": "Detach"},
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var item map[string]interface{}
		readJSON(t, resp, &item)

		itemData, ok := item["item_data"].(map[string]interface{})
		require.True(t, ok, "item_data should be a JSON object")

		room1, ok := itemData["room-1"].(map[string]interface{})
		require.True(t, ok, "room-1 value should be a JSON object")
		assert.Equal(t, "24 SF", room1["count"])

		room2, ok := itemData["room-2"].(map[string]interface{})
		require.True(t, ok, "room-2 value should be a JSON object")
		assert.Equal(t, "36 SF", room2["count"])
		assert.Equal(t, map[string]interface{}{"After Hours": true}, room2["booleans"])
		assert.Equal(t, map[string]interface{}{"Detach/Reset": "Detach"}, room2["selections"])

		replaceResp := doRequest(t, http.MethodPut, "/api/v1/line-items/"+lineItemID+"/values/room-2", map[string]interface{}{
			"count":      "12 SF",
			"booleans":   map[string]interface{}{},
			"selections": map[string]interface{}{},
		})
		defer replaceResp.Body.Close()
		require.Equal(t, http.StatusOK, replaceResp.StatusCode)

		var replacedItem map[string]interface{}
		readJSON(t, replaceResp, &replacedItem)
		replacedData := replacedItem["item_data"].(map[string]interface{})
		assert.Equal(t, "24 SF", replacedData["room-1"].(map[string]interface{})["count"])
		assert.Equal(t, map[string]interface{}{
			"count": "12 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{},
		}, replacedData["room-2"])
	})

	t.Run("PUT /line-items/:id/values/:roomId rejects malformed values without changing data", func(t *testing.T) {
		require.NotEmpty(t, lineItemID)

		invalidValues := []struct {
			name string
			body interface{}
		}{
			{name: "partial object", body: map[string]interface{}{"count": "5"}},
			{name: "string", body: "garbage"},
			{name: "array", body: []interface{}{1, 2}},
		}
		for _, tc := range invalidValues {
			t.Run(tc.name, func(t *testing.T) {
				resp := doRequest(t, http.MethodPut, "/api/v1/line-items/"+lineItemID+"/values/room-2", tc.body)
				defer resp.Body.Close()
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
			})
		}

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var items []map[string]interface{}
		readJSON(t, resp, &items)
		var updatedItem map[string]interface{}
		for _, item := range items {
			if item["id"] == lineItemID {
				updatedItem = item
				break
			}
		}
		require.NotNil(t, updatedItem)
		itemData, ok := updatedItem["item_data"].(map[string]interface{})
		require.True(t, ok, "item_data should remain a JSON object")
		assert.Equal(t, map[string]interface{}{
			"count": "12 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{},
		}, itemData["room-2"])
	})

	t.Run("DELETE /line-items/:id removes a line item", func(t *testing.T) {
		require.NotEmpty(t, lineItemID)

		resp := doRequest(t, http.MethodDelete, "/api/v1/line-items/"+lineItemID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("GET /jobs/:id/line-items returns one item after delete", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var items []map[string]interface{}
		readJSON(t, resp, &items)
		assert.Len(t, items, 1)
	})

	t.Run("POST duplicate line item returns 409 naming the item", func(t *testing.T) {
		jobResp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
			"insured_first_name": "Duplicate",
			"insured_last_name":  "Test",
			"property_address":   "456 Conflict Ave",
			"date_of_loss":       "2025-07-20",
		})
		defer jobResp.Body.Close()
		require.Equal(t, http.StatusCreated, jobResp.StatusCode)

		var job map[string]interface{}
		readJSON(t, jobResp, &job)
		duplicateJobID, ok := job["id"].(string)
		require.True(t, ok, "id should be a string")
		require.NotEmpty(t, duplicateJobID)

		roomA := map[string]interface{}{
			"count":      "24 SF",
			"booleans":   map[string]interface{}{"After Hours": true},
			"selections": map[string]interface{}{"Detach/Reset": "Detach"},
		}
		firstResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+duplicateJobID+"/line-items", map[string]interface{}{
			"item_name": "X",
			"item_data": map[string]interface{}{"roomA": roomA},
		})
		defer firstResp.Body.Close()
		require.Equal(t, http.StatusCreated, firstResp.StatusCode)

		// A second POST for the same item name conflicts with the unique index on
		// (job_id, item_name). It must read as a client error naming the item —
		// not a 500 — so the app can tell the user which item was already there.
		duplicateResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+duplicateJobID+"/line-items", map[string]interface{}{
			"item_name": "X",
			"item_data": map[string]interface{}{
				"job": map[string]interface{}{
					"count":      "1 EA",
					"booleans":   map[string]interface{}{},
					"selections": map[string]interface{}{},
				},
			},
		})
		defer duplicateResp.Body.Close()
		require.Equal(t, http.StatusConflict, duplicateResp.StatusCode)

		var errBody map[string]interface{}
		readJSON(t, duplicateResp, &errBody)
		message, ok := errBody["message"].(string)
		require.True(t, ok, "error body should carry a message")
		assert.Contains(t, message, "X", "message should name the conflicting item")
		assert.NotContains(t, message, "23505", "message should not leak the SQLSTATE")
		assert.NotContains(t, message, "constraint", "message should not leak the constraint name")

		// The rejected POST must not have disturbed the existing row.
		listResp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+duplicateJobID+"/line-items", nil)
		defer listResp.Body.Close()
		require.Equal(t, http.StatusOK, listResp.StatusCode)

		var items []map[string]interface{}
		readJSON(t, listResp, &items)
		require.Len(t, items, 1)
		assert.Equal(t, "X", items[0]["item_name"])

		itemData, ok := items[0]["item_data"].(map[string]interface{})
		require.True(t, ok, "item_data should be a JSON object")
		assert.Equal(t, roomA, itemData["roomA"])
		assert.NotContains(t, itemData, "job", "the rejected POST must not have merged its data")
	})

	// ---- PDF ----

	t.Run("GET /jobs/:id/pdf returns 404 when none generated", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/pdf", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("POST /jobs/:id/pdf generates and stores a PDF", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/pdf", nil)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		readJSON(t, resp, &result)
		url, ok := result["url"].(string)
		require.True(t, ok, "url should be a string")
		require.NotEmpty(t, url)
		assert.NotEmpty(t, result["generated_at"])

		// Download from the presigned URL and check the PDF magic bytes
		dl, err := http.Get(url)
		require.NoError(t, err)
		defer dl.Body.Close()
		require.Equal(t, http.StatusOK, dl.StatusCode)
		pdf, err := io.ReadAll(dl.Body)
		require.NoError(t, err)
		require.Greater(t, len(pdf), 4)
		assert.Equal(t, "%PDF", string(pdf[:4]))
	})

	t.Run("GET /jobs/:id/pdf returns a URL after generation", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID+"/pdf", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		readJSON(t, resp, &result)
		assert.NotEmpty(t, result["url"])
		assert.NotEmpty(t, result["generated_at"])
	})

	t.Run("GET /jobs/:id reflects pdf_generated_at", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var job map[string]interface{}
		readJSON(t, resp, &job)
		assert.NotEmpty(t, job["pdf_generated_at"])
	})

	t.Run("POST /jobs/:id/pdf returns 404 for non-existent job", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/00000000-0000-0000-0000-000000000000/pdf", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	// ---- Delete Job ----

	t.Run("DELETE /jobs/:id permanently deletes the job and its line items", func(t *testing.T) {
		require.NotEmpty(t, jobID2)

		// Give the job a line item so the FK cascade is exercised
		createResp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID2+"/line-items", map[string]interface{}{
			"item_name": "Tear Out Carpet - SF",
			"item_data": map[string]interface{}{
				"room-1": map[string]interface{}{"count": "40 SF", "booleans": map[string]interface{}{}, "selections": map[string]interface{}{}},
			},
		})
		defer createResp.Body.Close()
		require.Equal(t, http.StatusCreated, createResp.StatusCode)

		resp := doRequest(t, http.MethodDelete, "/api/v1/jobs/"+jobID2, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)

		getResp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID2, nil)
		defer getResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, getResp.StatusCode)

		// The line-items list endpoint doesn't check job existence, so a
		// deleted job yields 200 + empty — which is exactly the cascade proof.
		itemsResp := doRequest(t, http.MethodGet, "/api/v1/jobs/"+jobID2+"/line-items", nil)
		defer itemsResp.Body.Close()
		assert.Equal(t, http.StatusOK, itemsResp.StatusCode)
		var items []json.RawMessage
		readJSON(t, itemsResp, &items)
		assert.Len(t, items, 0)
	})

	t.Run("DELETE /jobs/:id returns 404 for an already-deleted job", func(t *testing.T) {
		require.NotEmpty(t, jobID2)

		resp := doRequest(t, http.MethodDelete, "/api/v1/jobs/"+jobID2, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	// ---- Error Cases ----

	t.Run("GET /jobs/:id returns 404 for non-existent job", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/00000000-0000-0000-0000-000000000000", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("GET /jobs/:id returns 404 for invalid UUID", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/not-a-uuid", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("POST /jobs with invalid date returns 400", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs", map[string]interface{}{
			"date_of_loss": "not-a-date",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("POST /jobs/:id/line-items with empty item_name returns 400", func(t *testing.T) {
		require.NotEmpty(t, jobID)

		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/line-items", map[string]interface{}{
			"item_name": "",
			"item_data": map[string]interface{}{},
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("POST /jobs/:id/line-items for non-existent job returns 404", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, "/api/v1/jobs/00000000-0000-0000-0000-000000000000/line-items", map[string]interface{}{
			"item_name": "Test Item",
		})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("GET /jobs/:id/line-items returns 404 for invalid job UUID", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, "/api/v1/jobs/not-a-uuid/line-items", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("DELETE /line-items/:id for non-existent item returns 404", func(t *testing.T) {
		resp := doRequest(t, http.MethodDelete, "/api/v1/line-items/00000000-0000-0000-0000-000000000000", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("DELETE /jobs/:id returns 404 for non-existent job", func(t *testing.T) {
		resp := doRequest(t, http.MethodDelete, "/api/v1/jobs/00000000-0000-0000-0000-000000000000", nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
