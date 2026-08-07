package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	exportTenantID = "20000000-0000-0000-0000-000000000002"
	exportJobID    = "30000000-0000-0000-0000-000000000003"
)

var exportTestCreatedAt = time.Date(2026, time.August, 5, 12, 0, 0, 0, time.UTC)

type exportFakeStore struct {
	job              *store.Job
	getJobErr        error
	images           []*store.Image
	pendingCreatedAt []time.Time
}

func (f *exportFakeStore) GetJob(_ context.Context, arg *store.GetJobParams) (*store.Job, error) {
	if f.getJobErr != nil {
		return nil, f.getJobErr
	}
	if arg.ID != f.job.ID || arg.TenantID != f.job.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.job, nil
}

func (*exportFakeStore) InsertPendingImage(context.Context, *store.InsertPendingImageParams) (*store.Image, error) {
	panic("unexpected InsertPendingImage")
}

func (*exportFakeStore) DeletePendingImage(context.Context, *store.DeletePendingImageParams) (int64, error) {
	panic("unexpected DeletePendingImage")
}

func (*exportFakeStore) GetImageForJob(context.Context, *store.GetImageForJobParams) (*store.Image, error) {
	panic("unexpected GetImageForJob")
}

func (*exportFakeStore) CompleteImage(context.Context, *store.CompleteImageParams) (*store.Image, error) {
	panic("unexpected CompleteImage")
}

func (f *exportFakeStore) ListImagesByJob(context.Context, *store.ListImagesByJobParams) ([]*store.Image, error) {
	return f.images, nil
}

func (f *exportFakeStore) CountCompleteImagesByJob(context.Context, *store.CountCompleteImagesByJobParams) (int64, error) {
	return int64(len(f.images)), nil
}

func (f *exportFakeStore) CountRecentPendingImagesByJob(_ context.Context, arg *store.CountRecentPendingImagesByJobParams) (int64, error) {
	var count int64
	for _, createdAt := range f.pendingCreatedAt {
		if createdAt.After(arg.CreatedAt.Time) {
			count++
		}
	}
	return count, nil
}

func (*exportFakeStore) GetImage(context.Context, *store.GetImageParams) (*store.Image, error) {
	panic("unexpected GetImage")
}

func (*exportFakeStore) DeleteImage(context.Context, *store.DeleteImageParams) error {
	panic("unexpected DeleteImage")
}

type exportFakeObjects struct {
	bodies    map[string]func() io.ReadCloser
	getErrors map[string]error
}

func (*exportFakeObjects) PresignPut(context.Context, string, string, int64, time.Duration) (string, map[string]string, error) {
	panic("unexpected PresignPut")
}

func (*exportFakeObjects) PresignGet(context.Context, string, time.Duration) (string, error) {
	panic("unexpected PresignGet")
}

func (*exportFakeObjects) Head(context.Context, string) (*objectstore.ObjectMetadata, error) {
	panic("unexpected Head")
}

func (f *exportFakeObjects) Get(_ context.Context, key string) (io.ReadCloser, error) {
	if err := f.getErrors[key]; err != nil {
		return nil, err
	}
	body, ok := f.bodies[key]
	if !ok {
		return nil, errors.New("missing fake body")
	}
	return body(), nil
}

func (*exportFakeObjects) Delete(context.Context, string) error {
	panic("unexpected Delete")
}

func TestPrepareExportFolderAndEntryNaming(t *testing.T) {
	t.Run("photos across rooms produce folders in room order", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"living","name":"Living Room"},{"id":"kitchen","name":"Kitchen"},{"id":"bath","name":"Bath"}]`,
			exportImage("living", "living.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("kitchen", "kitchen.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("bath", "bath.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Living Room", "Kitchen", "Bath"}, exportFolders(plan))
	})

	t.Run("empty room produces no folder", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"empty","name":"Empty"},{"id":"used","name":"Used"}]`,
			exportImage("used", "used.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Used"}, exportFolders(plan))
	})

	t.Run("duplicate room names remain separate", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"k1","name":"Kitchen"},{"id":"k2","name":"Kitchen"}]`,
			exportImage("k1", "first.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("k2", "second.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Kitchen", "Kitchen (2)"}, exportFolders(plan))
		assert.Equal(t, []ExportEntry{
			{
				ObjectKey: "first.jpg",
				ZipPath:   "Kitchen/2026-08-05/Kitchen-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
			{
				ObjectKey: "second.jpg",
				ZipPath:   "Kitchen (2)/2026-08-05/Kitchen (2)-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
		}, plan.Entries)
	})

	t.Run("empty duplicate is dropped before disambiguation", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"empty","name":"Kitchen"},{"id":"used","name":"Kitchen"}]`,
			exportImage("used", "1.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("used", "2.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("used", "3.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Kitchen"}, exportFolders(plan))
	})

	t.Run("generated suffix does not collide with a literal room name", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"k1","name":"Kitchen"},{"id":"k2","name":"Kitchen"},{"id":"k3","name":"Kitchen (2)"}]`,
			exportImage("k1", "first.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("k2", "second.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("k3", "third.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(
			t,
			[]string{"Kitchen", "Kitchen (2)", "Kitchen (2) (2)"},
			exportFolders(plan),
		)
		assert.Equal(t, []ExportEntry{
			{
				ObjectKey: "first.jpg",
				ZipPath:   "Kitchen/2026-08-05/Kitchen-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
			{
				ObjectKey: "second.jpg",
				ZipPath:   "Kitchen (2)/2026-08-05/Kitchen (2)-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
			{
				ObjectKey: "third.jpg",
				ZipPath:   "Kitchen (2) (2)/2026-08-05/Kitchen (2) (2)-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
		}, plan.Entries)
	})

	t.Run("job-level photo is unassigned", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("job", "job-photo.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Unassigned"}, exportFolders(plan))
	})

	t.Run("orphan bucket follows a real Unassigned room", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"real","name":"Unassigned"}]`,
			exportImage("missing", "orphan.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("real", "real.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Unassigned", "Unassigned (2)"}, exportFolders(plan))
		assert.Equal(t, "real.jpg", plan.Entries[0].ObjectKey)
		assert.Equal(t, "orphan.jpg", plan.Entries[1].ObjectKey)
	})

	t.Run("entries retain created order and use content type extension", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("room", "later-name.jpg", "image/jpeg", exportTestCreatedAt),
			exportImage("room", "first-name.png", "image/png", exportTestCreatedAt),
			exportImage("room", "fallback.webp", "image/unknown", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []ExportEntry{
			{
				ObjectKey: "later-name.jpg",
				ZipPath:   "Kitchen/2026-08-05/Kitchen-01.jpg",
				CreatedAt: exportTestCreatedAt,
			},
			{
				ObjectKey: "first-name.png",
				ZipPath:   "Kitchen/2026-08-05/Kitchen-02.png",
				CreatedAt: exportTestCreatedAt,
			},
			{
				ObjectKey: "fallback.webp",
				ZipPath:   "Kitchen/2026-08-05/Kitchen-03.webp",
				CreatedAt: exportTestCreatedAt,
			},
		}, plan.Entries)
	})
}

func TestPrepareExportDateFolders(t *testing.T) {
	t.Run("emits ISO date folders oldest first with continuous room numbering", func(t *testing.T) {
		augustFourthMorning := time.Date(2026, time.August, 4, 15, 0, 0, 0, time.UTC)
		augustFourthAfternoon := time.Date(2026, time.August, 4, 20, 0, 0, 0, time.UTC)
		augustFifth := time.Date(2026, time.August, 5, 16, 0, 0, 0, time.UTC)
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("room", "first.jpg", "image/jpeg", augustFourthMorning),
			exportImage("room", "second.jpg", "image/jpeg", augustFourthAfternoon),
			exportImage("room", "third.jpg", "image/jpeg", augustFifth),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{
			"Kitchen/2026-08-04/Kitchen-01.jpg",
			"Kitchen/2026-08-04/Kitchen-02.jpg",
			"Kitchen/2026-08-05/Kitchen-03.jpg",
		}, exportPaths(plan))
	})

	t.Run("uses the supplied timezone for an evening timestamp", func(t *testing.T) {
		createdAt := time.Date(2026, time.August, 7, 0, 30, 0, 0, time.UTC)
		denver, err := time.LoadLocation("America/Denver")
		require.NoError(t, err)
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("room", "evening.jpg", "image/jpeg", createdAt),
		)

		plan := requireExportPlanInLocation(t, svc, denver)

		assert.Equal(t, "Kitchen/2026-08-06/Kitchen-01.jpg", plan.Entries[0].ZipPath)
	})

	t.Run("nil location falls back to UTC", func(t *testing.T) {
		createdAt := time.Date(2026, time.August, 7, 0, 30, 0, 0, time.UTC)
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("room", "evening.jpg", "image/jpeg", createdAt),
		)

		plan, err := svc.PrepareExport(
			context.Background(), exportTenantID, exportJobID, true, nil,
		)

		require.NoError(t, err)
		assert.Equal(t, "Kitchen/2026-08-07/Kitchen-01.jpg", plan.Entries[0].ZipPath)
	})

	t.Run("date-groups the Unassigned bucket", func(t *testing.T) {
		createdAt := time.Date(2026, time.August, 5, 16, 0, 0, 0, time.UTC)
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("deleted-room", "orphan.jpg", "image/jpeg", createdAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "Unassigned/2026-08-05/Unassigned-01.jpg", plan.Entries[0].ZipPath)
	})
}

func TestPrepareExportSanitization(t *testing.T) {
	tests := []struct {
		name       string
		roomName   string
		wantFolder string
	}{
		{name: "path separators", roomName: "Kitchen/Bath", wantFolder: "Kitchen_Bath"},
		{name: "control characters", roomName: "Kit\x00chen\nBath", wantFolder: "Kit_chen_Bath"},
		{name: "empty fallback", roomName: " ... ", wantFolder: "Unnamed Room"},
		{name: "long name", roomName: strings.Repeat("a", 70), wantFolder: strings.Repeat("a", 60)},
		{
			name:       "space exposed at truncation boundary",
			roomName:   strings.Repeat("a", 59) + " " + "tail",
			wantFolder: strings.Repeat("a", 59),
		},
		{
			name:       "dot exposed at truncation boundary",
			roomName:   strings.Repeat("a", 59) + "." + "tail",
			wantFolder: strings.Repeat("a", 59),
		},
		{name: "slash-only room remains distinct", roomName: "///", wantFolder: "___"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rooms := `[{"id":"room","name":` + quotedJSON(test.roomName) + `}]`
			svc, _ := newExportTestService(
				rooms,
				exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
			)

			plan := requireExportPlan(t, svc)

			assert.Equal(t, []string{test.wantFolder}, exportFolders(plan))
		})
	}

	t.Run("multibyte truncation remains valid UTF-8", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"`+strings.Repeat("界", 61)+`"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)
		folder := exportFolders(plan)[0]

		assert.True(t, utf8.ValidString(folder))
		assert.Equal(t, 60, utf8.RuneCountInString(folder))
	})
}

func TestPrepareExportFilename(t *testing.T) {
	t.Run("insured name produces filename", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)
		fakeStore.job.InsuredFirstName = pgtype.Text{String: "First", Valid: true}
		fakeStore.job.InsuredLastName = pgtype.Text{String: "Last", Valid: true}

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "First Last-images.zip", plan.Filename)
	})

	t.Run("missing insured name uses job id", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "job-30000000-images.zip", plan.Filename)
	})

	t.Run("insured name without letters or numbers uses job id", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)
		fakeStore.job.InsuredFirstName = pgtype.Text{String: "///", Valid: true}

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "job-30000000-images.zip", plan.Filename)
	})
}

func TestPrepareExportPendingAndValidation(t *testing.T) {
	t.Run("recent pending upload conflicts", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)
		fakeStore.pendingCreatedAt = []time.Time{
			time.Now().UTC().Add(-time.Minute),
			time.Now().UTC().Add(-2 * time.Minute),
		}

		_, err := svc.PrepareExport(
			context.Background(), exportTenantID, exportJobID, false, time.UTC,
		)

		assert.ErrorIs(t, err, ErrConflict)
	})

	t.Run("pending upload older than ttl does not block", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)
		fakeStore.pendingCreatedAt = []time.Time{
			time.Now().UTC().Add(-imageUploadPresignTTL - time.Second),
		}

		_, err := svc.PrepareExport(
			context.Background(), exportTenantID, exportJobID, false, time.UTC,
		)

		require.NoError(t, err)
	})

	t.Run("acknowledgement allows export with pending uploads", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "complete.jpg", "image/jpeg", exportTestCreatedAt),
		)
		fakeStore.pendingCreatedAt = []time.Time{time.Now().UTC()}

		plan, err := svc.PrepareExport(
			context.Background(), exportTenantID, exportJobID, true, time.UTC,
		)

		require.NoError(t, err)
		require.Len(t, plan.Entries, 1)
		assert.Equal(t, "complete.jpg", plan.Entries[0].ObjectKey)
	})

	t.Run("zero complete photos is validation error", func(t *testing.T) {
		svc, _ := newExportTestService(`[{"id":"room","name":"Room"}]`)

		_, err := svc.PrepareExport(
			context.Background(), exportTenantID, exportJobID, true, time.UTC,
		)

		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("job from another tenant is not found", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg", exportTestCreatedAt),
		)

		_, err := svc.PrepareExport(
			context.Background(),
			"40000000-0000-0000-0000-000000000004",
			exportJobID,
			true,
			time.UTC,
		)

		assert.ErrorIs(t, err, ErrNotFound)
	})
}

func TestWriteExportZip(t *testing.T) {
	t.Run("writes entries with planned paths and contents", func(t *testing.T) {
		objects := &exportFakeObjects{
			bodies: map[string]func() io.ReadCloser{
				"one": func() io.ReadCloser { return io.NopCloser(strings.NewReader("first")) },
				"two": func() io.ReadCloser { return io.NopCloser(strings.NewReader("second")) },
			},
		}
		svc := NewImageService(nil, objects)
		plan := &ExportPlan{Entries: []ExportEntry{
			{ObjectKey: "one", ZipPath: "Kitchen/Kitchen-01.jpg"},
			{ObjectKey: "two", ZipPath: "Bath/Bath-01.png"},
		}}
		var output bytes.Buffer

		err := svc.WriteExportZip(context.Background(), plan, &output)

		require.NoError(t, err)
		reader, err := zip.NewReader(bytes.NewReader(output.Bytes()), int64(output.Len()))
		require.NoError(t, err)
		require.Len(t, reader.File, 2)
		for i, want := range []struct {
			name string
			body string
		}{
			{name: "Kitchen/Kitchen-01.jpg", body: "first"},
			{name: "Bath/Bath-01.png", body: "second"},
		} {
			assert.Equal(t, want.name, reader.File[i].Name)
			body, err := reader.File[i].Open()
			require.NoError(t, err)
			data, err := io.ReadAll(body)
			require.NoError(t, err)
			require.NoError(t, body.Close())
			assert.Equal(t, want.body, string(data))
		}
	})

	t.Run("closes every fetched body including copy errors", func(t *testing.T) {
		first := &trackingReadCloser{Reader: strings.NewReader("first")}
		second := &trackingReadCloser{Reader: errorReader{}}
		objects := &exportFakeObjects{
			bodies: map[string]func() io.ReadCloser{
				"one": func() io.ReadCloser { return first },
				"two": func() io.ReadCloser { return second },
			},
		}
		svc := NewImageService(nil, objects)
		plan := &ExportPlan{Entries: []ExportEntry{
			{ObjectKey: "one", ZipPath: "Room/Room-01.jpg"},
			{ObjectKey: "two", ZipPath: "Room/Room-02.jpg"},
		}}

		err := svc.WriteExportZip(context.Background(), plan, io.Discard)

		require.Error(t, err)
		assert.True(t, first.closed)
		assert.True(t, second.closed)
	})

	// Closing every body by the time WriteExportZip returns is not enough: a
	// `defer body.Close()` written inside the streaming loop satisfies that and
	// still pins one connection per photo open until the whole export finishes.
	// Assert each body is already closed before the next object is fetched.
	t.Run("closes each body before fetching the next object", func(t *testing.T) {
		var opened []*trackingReadCloser
		newBody := func(content string) func() io.ReadCloser {
			return func() io.ReadCloser {
				for i, previous := range opened {
					assert.True(t, previous.closed,
						"body %d was still open when the next object was fetched", i)
				}
				body := &trackingReadCloser{Reader: strings.NewReader(content)}
				opened = append(opened, body)
				return body
			}
		}
		objects := &exportFakeObjects{
			bodies: map[string]func() io.ReadCloser{
				"one":   newBody("first"),
				"two":   newBody("second"),
				"three": newBody("third"),
			},
		}
		svc := NewImageService(nil, objects)
		plan := &ExportPlan{Entries: []ExportEntry{
			{ObjectKey: "one", ZipPath: "Room/Room-01.jpg"},
			{ObjectKey: "two", ZipPath: "Room/Room-02.jpg"},
			{ObjectKey: "three", ZipPath: "Room/Room-03.jpg"},
		}}

		require.NoError(t, svc.WriteExportZip(context.Background(), plan, io.Discard))
		require.Len(t, opened, 3)
	})

	t.Run("returns the object key when a photo cannot be fetched", func(t *testing.T) {
		objects := &exportFakeObjects{
			bodies: map[string]func() io.ReadCloser{
				"one": func() io.ReadCloser { return io.NopCloser(strings.NewReader("first")) },
			},
			getErrors: map[string]error{"two": errors.New("get failed")},
		}
		svc := NewImageService(nil, objects)
		plan := &ExportPlan{Entries: []ExportEntry{
			{ObjectKey: "one", ZipPath: "Room/Room-01.jpg"},
			{ObjectKey: "two", ZipPath: "Room/Room-02.jpg"},
		}}

		err := svc.WriteExportZip(context.Background(), plan, io.Discard)

		var objectErr *ExportObjectError
		require.ErrorAs(t, err, &objectErr)
		assert.Equal(t, "two", objectErr.ObjectKey)
	})
}

type trackingReadCloser struct {
	io.Reader
	closed bool
}

func (r *trackingReadCloser) Close() error {
	r.closed = true
	return nil
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func newExportTestService(rooms string, images ...*store.Image) (*ImageService, *exportFakeStore) {
	tenantID := uuid.MustParse(exportTenantID)
	jobID := uuid.MustParse(exportJobID)
	fakeStore := &exportFakeStore{
		job: &store.Job{
			ID:       pgtype.UUID{Bytes: jobID, Valid: true},
			TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
			Rooms:    []byte(rooms),
		},
		images: images,
	}
	return NewImageService(fakeStore, &exportFakeObjects{}), fakeStore
}

func exportImage(roomID, objectKey, contentType string, createdAt time.Time) *store.Image {
	return &store.Image{
		RoomID:      roomID,
		ObjectKey:   objectKey,
		ContentType: contentType,
		CreatedAt:   pgtype.Timestamptz{Time: createdAt, Valid: true},
	}
}

func requireExportPlan(t *testing.T, svc *ImageService) *ExportPlan {
	t.Helper()
	return requireExportPlanInLocation(t, svc, time.UTC)
}

func requireExportPlanInLocation(
	t *testing.T,
	svc *ImageService,
	loc *time.Location,
) *ExportPlan {
	t.Helper()
	plan, err := svc.PrepareExport(
		context.Background(), exportTenantID, exportJobID, true, loc,
	)
	require.NoError(t, err)
	return plan
}

func exportPaths(plan *ExportPlan) []string {
	paths := make([]string, len(plan.Entries))
	for i, entry := range plan.Entries {
		paths[i] = entry.ZipPath
	}
	return paths
}

func exportFolders(plan *ExportPlan) []string {
	var folders []string
	for _, entry := range plan.Entries {
		folder, _, _ := strings.Cut(entry.ZipPath, "/")
		if len(folders) == 0 || folders[len(folders)-1] != folder {
			folders = append(folders, folder)
		}
	}
	return folders
}

func quotedJSON(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}
