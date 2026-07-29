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

type exportFakeStore struct {
	job                *store.Job
	getJobErr          error
	images             []*store.Image
	pendingCreatedAt   []time.Time
	pendingCountCalls  int
	completeCountCalls int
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
	f.completeCountCalls++
	return int64(len(f.images)), nil
}

func (f *exportFakeStore) CountRecentPendingImagesByJob(_ context.Context, arg *store.CountRecentPendingImagesByJobParams) (int64, error) {
	f.pendingCountCalls++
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
			exportImage("living", "living.jpg", "image/jpeg"),
			exportImage("kitchen", "kitchen.jpg", "image/jpeg"),
			exportImage("bath", "bath.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Living Room", "Kitchen", "Bath"}, exportFolders(plan))
	})

	t.Run("empty room produces no folder", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"empty","name":"Empty"},{"id":"used","name":"Used"}]`,
			exportImage("used", "used.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Used"}, exportFolders(plan))
		require.Len(t, plan.Entries, 1)
	})

	t.Run("duplicate room names remain separate", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"k1","name":"Kitchen"},{"id":"k2","name":"Kitchen"}]`,
			exportImage("k1", "first.jpg", "image/jpeg"),
			exportImage("k2", "second.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Kitchen", "Kitchen (2)"}, exportFolders(plan))
		assert.Equal(t, []ExportEntry{
			{ObjectKey: "first.jpg", ZipPath: "Kitchen/Kitchen-01.jpg"},
			{ObjectKey: "second.jpg", ZipPath: "Kitchen (2)/Kitchen (2)-01.jpg"},
		}, plan.Entries)
	})

	t.Run("empty duplicate is dropped before disambiguation", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"empty","name":"Kitchen"},{"id":"used","name":"Kitchen"}]`,
			exportImage("used", "1.jpg", "image/jpeg"),
			exportImage("used", "2.jpg", "image/jpeg"),
			exportImage("used", "3.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Kitchen"}, exportFolders(plan))
	})

	t.Run("generated suffix does not collide with a literal room name", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"k1","name":"Kitchen"},{"id":"k2","name":"Kitchen"},{"id":"k3","name":"Kitchen (2)"}]`,
			exportImage("k1", "first.jpg", "image/jpeg"),
			exportImage("k2", "second.jpg", "image/jpeg"),
			exportImage("k3", "third.jpg", "image/jpeg"),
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
				ZipPath:   "Kitchen/Kitchen-01.jpg",
			},
			{
				ObjectKey: "second.jpg",
				ZipPath:   "Kitchen (2)/Kitchen (2)-01.jpg",
			},
			{
				ObjectKey: "third.jpg",
				ZipPath:   "Kitchen (2) (2)/Kitchen (2) (2)-01.jpg",
			},
		}, plan.Entries)
	})

	for _, test := range []struct {
		name   string
		roomID string
	}{
		{name: "unknown room is unassigned", roomID: "missing"},
		{name: "job sentinel is unassigned", roomID: "job"},
	} {
		t.Run(test.name, func(t *testing.T) {
			svc, _ := newExportTestService(
				`[{"id":"room","name":"Room"}]`,
				exportImage(test.roomID, "orphan.jpg", "image/jpeg"),
			)

			plan := requireExportPlan(t, svc)

			assert.Equal(t, []string{"Unassigned"}, exportFolders(plan))
		})
	}

	t.Run("orphan bucket follows a real Unassigned room", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"real","name":"Unassigned"}]`,
			exportImage("missing", "orphan.jpg", "image/jpeg"),
			exportImage("real", "real.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []string{"Unassigned", "Unassigned (2)"}, exportFolders(plan))
		assert.Equal(t, "real.jpg", plan.Entries[0].ObjectKey)
		assert.Equal(t, "orphan.jpg", plan.Entries[1].ObjectKey)
	})

	t.Run("entries retain created order and use content type extension", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Kitchen"}]`,
			exportImage("room", "later-name.jpg", "image/jpeg"),
			exportImage("room", "first-name.png", "image/png"),
			exportImage("room", "fallback.webp", "image/unknown"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, []ExportEntry{
			{ObjectKey: "later-name.jpg", ZipPath: "Kitchen/Kitchen-01.jpg"},
			{ObjectKey: "first-name.png", ZipPath: "Kitchen/Kitchen-02.png"},
			{ObjectKey: "fallback.webp", ZipPath: "Kitchen/Kitchen-03.webp"},
		}, plan.Entries)
	})

	t.Run("numbering crosses from 09 to 10", func(t *testing.T) {
		images := make([]*store.Image, 10)
		for i := range images {
			images[i] = exportImage("room", string(rune('a'+i))+".jpg", "image/jpeg")
		}
		svc, _ := newExportTestService(`[{"id":"room","name":"Kitchen"}]`, images...)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "Kitchen/Kitchen-09.jpg", plan.Entries[8].ZipPath)
		assert.Equal(t, "Kitchen/Kitchen-10.jpg", plan.Entries[9].ZipPath)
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
		{name: "empty fallback", roomName: " ... ", wantFolder: "Room"},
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
			svc, _ := newExportTestService(rooms, exportImage("room", "photo.jpg", "image/jpeg"))

			plan := requireExportPlan(t, svc)

			assert.Equal(t, []string{test.wantFolder}, exportFolders(plan))
		})
	}

	t.Run("multibyte truncation remains valid UTF-8", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"`+strings.Repeat("界", 61)+`"}]`,
			exportImage("room", "photo.jpg", "image/jpeg"),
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
			exportImage("room", "photo.jpg", "image/jpeg"),
		)
		fakeStore.job.InsuredFirstName = pgtype.Text{String: "First", Valid: true}
		fakeStore.job.InsuredLastName = pgtype.Text{String: "Last", Valid: true}

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "First Last-images.zip", plan.Filename)
	})

	t.Run("missing insured name uses job id", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg"),
		)

		plan := requireExportPlan(t, svc)

		assert.Equal(t, "job-30000000-images.zip", plan.Filename)
	})

	for _, name := range []string{"...", "///"} {
		t.Run("non-alphanumeric "+name+" uses job id", func(t *testing.T) {
			svc, fakeStore := newExportTestService(
				`[{"id":"room","name":"Room"}]`,
				exportImage("room", "photo.jpg", "image/jpeg"),
			)
			fakeStore.job.InsuredFirstName = pgtype.Text{String: name, Valid: true}

			plan := requireExportPlan(t, svc)

			assert.Equal(t, "job-30000000-images.zip", plan.Filename)
		})
	}
}

func TestPrepareExportPendingAndValidation(t *testing.T) {
	t.Run("recent pending upload conflicts with its count", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg"),
		)
		fakeStore.pendingCreatedAt = []time.Time{
			time.Now().UTC().Add(-time.Minute),
			time.Now().UTC().Add(-2 * time.Minute),
		}

		_, err := svc.PrepareExport(context.Background(), exportTenantID, exportJobID, false)

		var pending *PendingUploadsError
		require.ErrorAs(t, err, &pending)
		assert.Equal(t, 2, pending.Count)
		assert.ErrorIs(t, err, ErrConflict)
	})

	t.Run("pending upload older than ttl does not block", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg"),
		)
		fakeStore.pendingCreatedAt = []time.Time{
			time.Now().UTC().Add(-imageUploadPresignTTL - time.Second),
		}

		_, err := svc.PrepareExport(context.Background(), exportTenantID, exportJobID, false)

		require.NoError(t, err)
	})

	t.Run("acknowledgement skips pending check and includes only complete images", func(t *testing.T) {
		svc, fakeStore := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "complete.jpg", "image/jpeg"),
		)
		fakeStore.pendingCreatedAt = []time.Time{time.Now().UTC()}

		plan, err := svc.PrepareExport(context.Background(), exportTenantID, exportJobID, true)

		require.NoError(t, err)
		require.Len(t, plan.Entries, 1)
		assert.Equal(t, "complete.jpg", plan.Entries[0].ObjectKey)
		assert.Zero(t, fakeStore.pendingCountCalls)
	})

	t.Run("zero complete photos is validation error", func(t *testing.T) {
		svc, _ := newExportTestService(`[{"id":"room","name":"Room"}]`)

		_, err := svc.PrepareExport(context.Background(), exportTenantID, exportJobID, true)

		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("job from another tenant is not found", func(t *testing.T) {
		svc, _ := newExportTestService(
			`[{"id":"room","name":"Room"}]`,
			exportImage("room", "photo.jpg", "image/jpeg"),
		)

		_, err := svc.PrepareExport(
			context.Background(),
			"40000000-0000-0000-0000-000000000004",
			exportJobID,
			true,
		)

		assert.ErrorIs(t, err, ErrNotFound)
	})
}

func TestWriteExportZip(t *testing.T) {
	t.Run("writes stored entries with planned paths and contents", func(t *testing.T) {
		createdAt := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC)
		objects := &exportFakeObjects{
			bodies: map[string]func() io.ReadCloser{
				"one": func() io.ReadCloser { return io.NopCloser(strings.NewReader("first")) },
				"two": func() io.ReadCloser { return io.NopCloser(strings.NewReader("second")) },
			},
		}
		svc := NewImageService(nil, objects)
		plan := &ExportPlan{Entries: []ExportEntry{
			{ObjectKey: "one", ZipPath: "Kitchen/Kitchen-01.jpg", CreatedAt: createdAt},
			{ObjectKey: "two", ZipPath: "Bath/Bath-01.png", CreatedAt: createdAt},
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
			assert.Equal(t, uint16(zip.Store), reader.File[i].Method)
			assert.True(t, reader.File[i].Modified.Equal(createdAt))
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

	t.Run("get failure leaves archive without central directory", func(t *testing.T) {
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
		var output bytes.Buffer

		err := svc.WriteExportZip(context.Background(), plan, &output)

		require.Error(t, err)
		_, zipErr := zip.NewReader(bytes.NewReader(output.Bytes()), int64(output.Len()))
		assert.Error(t, zipErr)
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

func exportImage(roomID, objectKey, contentType string) *store.Image {
	return &store.Image{
		RoomID:      roomID,
		ObjectKey:   objectKey,
		ContentType: contentType,
	}
}

func requireExportPlan(t *testing.T, svc *ImageService) *ExportPlan {
	t.Helper()
	plan, err := svc.PrepareExport(context.Background(), exportTenantID, exportJobID, true)
	require.NoError(t, err)
	return plan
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
