package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var jobReportPriorGeneratedAt = time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

type fakeJobReportComposer struct {
	composition *JobReportComposition
	err         error
	calls       int
}

func (f *fakeJobReportComposer) Compose(
	_ context.Context, _, _, _ string,
) (*JobReportComposition, error) {
	f.calls++
	return f.composition, f.err
}

type fakeJobReportPublicationRenderer struct {
	result *JobReportPDFRenderResult
	err    error
}

func (f *fakeJobReportPublicationRenderer) Render(
	_ context.Context, _ *JobReportComposition,
) (*JobReportPDFRenderResult, error) {
	return f.result, f.err
}

type fakeJobReportPublicationObjects struct {
	uploadedKeys   []string
	uploadedPDFs   [][]byte
	uploadErr      error
	presignErr     error
	presignedKeys  []string
	presignedNames []string
	deletedKeys    []string
}

func (f *fakeJobReportPublicationObjects) Delete(_ context.Context, key string) error {
	f.deletedKeys = append(f.deletedKeys, key)
	return nil
}

func (f *fakeJobReportPublicationObjects) Upload(
	_ context.Context, key string, body []byte, _ string,
) error {
	if f.uploadErr != nil {
		return f.uploadErr
	}
	f.uploadedKeys = append(f.uploadedKeys, key)
	f.uploadedPDFs = append(f.uploadedPDFs, body)
	return nil
}

func (f *fakeJobReportPublicationObjects) PresignDownload(
	_ context.Context,
	key string,
	filename string,
	_ time.Duration,
) (string, error) {
	if f.presignErr != nil {
		return "", f.presignErr
	}
	f.presignedKeys = append(f.presignedKeys, key)
	f.presignedNames = append(f.presignedNames, filename)
	return "signed:" + key, nil
}

// fakeJobReportPublicationRecords holds the current-report record as state so
// tests can assert that failed operations leave it untouched.
type fakeJobReportPublicationRecords struct {
	report          *store.JobReport
	getJobReportErr error
	upsertErr       error
}

func (f *fakeJobReportPublicationRecords) GetJobReport(
	_ context.Context, arg *store.GetJobReportParams,
) (*store.JobReport, error) {
	if f.getJobReportErr != nil {
		return nil, f.getJobReportErr
	}
	if f.report == nil || arg.JobID != f.report.JobID || arg.TenantID != f.report.TenantID {
		return nil, pgx.ErrNoRows
	}
	return f.report, nil
}

func (f *fakeJobReportPublicationRecords) PublishJobReport(
	_ context.Context, arg *store.PublishJobReportParams,
) (*store.PublishedJobReport, error) {
	if f.upsertErr != nil {
		return nil, f.upsertErr
	}
	previousObjectKey := ""
	if f.report != nil {
		previousObjectKey = f.report.ObjectKey
	}
	f.report = &store.JobReport{
		JobID:       arg.JobID,
		TenantID:    arg.TenantID,
		ObjectKey:   arg.ObjectKey,
		Filename:    arg.Filename,
		GeneratedAt: arg.GeneratedAt,
	}
	return &store.PublishedJobReport{Report: f.report, PreviousObjectKey: previousObjectKey}, nil
}

func newJobReportPublicationTestService(
	composer *fakeJobReportComposer,
	renderer *fakeJobReportPublicationRenderer,
	objects *fakeJobReportPublicationObjects,
	records *fakeJobReportPublicationRecords,
) *JobReportPublicationService {
	return NewJobReportPublicationService(composer, renderer, objects, records)
}

// publicationTestComposition returns the snapshot a composed report would carry.
func publicationTestComposition() *JobReportComposition {
	return &JobReportComposition{
		JobID:       jobReportTestJobID,
		Filename:    "First-Last-job-report.pdf",
		TenantName:  jobReportTestTenantName,
		GeneratedAt: jobReportTestNow,
	}
}

// publicationTestPriorReport returns the current-report record a previous
// successful generation left behind.
func publicationTestPriorReport() *store.JobReport {
	return &store.JobReport{
		JobID:       pgtype.UUID{Bytes: uuid.MustParse(jobReportTestJobID), Valid: true},
		TenantID:    pgtype.UUID{Bytes: uuid.MustParse(jobReportTestTenantID), Valid: true},
		ObjectKey:   "job-reports/prior/report.pdf",
		Filename:    "First-Last-job-report.pdf",
		GeneratedAt: pgtype.Timestamptz{Time: jobReportPriorGeneratedAt, Valid: true},
	}
}

func TestJobReportPublicationGeneratePublishesSnapshot(t *testing.T) {
	composer := &fakeJobReportComposer{composition: publicationTestComposition()}
	renderer := &fakeJobReportPublicationRenderer{result: &JobReportPDFRenderResult{
		Filename: "First-Last-job-report.pdf",
		PDF:      []byte("%PDF-published"),
	}}
	objects := &fakeJobReportPublicationObjects{}
	records := &fakeJobReportPublicationRecords{report: publicationTestPriorReport()}
	svc := newJobReportPublicationTestService(composer, renderer, objects, records)

	result, err := svc.Generate(
		context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC",
	)

	require.NoError(t, err)
	require.Len(t, objects.uploadedKeys, 1)
	assert.Equal(t, []byte("%PDF-published"), objects.uploadedPDFs[0])
	assert.Equal(t, []string{objects.uploadedKeys[0]}, objects.presignedKeys,
		"the signed URL must point at the uploaded object")
	assert.Equal(t, []string{"First-Last-job-report.pdf"}, objects.presignedNames)
	assert.Equal(t, "signed:"+objects.uploadedKeys[0], result.URL)
	assert.Equal(t, "First-Last-job-report.pdf", result.Filename)
	assert.Equal(t, jobReportTestNow, result.GeneratedAt)
	assert.Equal(t, objects.uploadedKeys[0], records.report.ObjectKey,
		"publication must point the current report at the uploaded object")
	assert.Equal(t, jobReportTestNow, records.report.GeneratedAt.Time)
	assert.True(t, strings.HasPrefix(objects.uploadedKeys[0], "job-reports/"), objects.uploadedKeys[0])
	assert.Equal(t, []string{"job-reports/prior/report.pdf"}, objects.deletedKeys)
}

func TestJobReportPublicationGenerateFailurePreservesCurrentReport(t *testing.T) {
	// Every stage starts from a working pipeline seeded with a prior current
	// report, then breaks exactly one collaborator before Generate runs.
	newPipeline := func() (
		*fakeJobReportComposer,
		*fakeJobReportPublicationRenderer,
		*fakeJobReportPublicationObjects,
		*fakeJobReportPublicationRecords,
		*JobReportPublicationService,
	) {
		composer := &fakeJobReportComposer{composition: publicationTestComposition()}
		renderer := &fakeJobReportPublicationRenderer{result: &JobReportPDFRenderResult{
			Filename: "First-Last-job-report.pdf",
			PDF:      []byte("%PDF-attempted"),
		}}
		objects := &fakeJobReportPublicationObjects{}
		records := &fakeJobReportPublicationRecords{
			report: publicationTestPriorReport(),
		}
		svc := newJobReportPublicationTestService(composer, renderer, objects, records)
		return composer, renderer, objects, records, svc
	}

	assertPreserved := func(
		t *testing.T,
		svc *JobReportPublicationService,
		records *fakeJobReportPublicationRecords,
		objects *fakeJobReportPublicationObjects,
		wantUploaded int,
		wantDeleted int,
	) {
		t.Helper()
		result, err := svc.Generate(
			context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC",
		)

		require.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorContains(t, err, jobReportTestJobID,
			"the error must name the job it failed for")
		require.Len(t, objects.uploadedKeys, wantUploaded)
		require.Len(t, objects.deletedKeys, wantDeleted)
		assert.Equal(t, "job-reports/prior/report.pdf", records.report.ObjectKey,
			"the prior current report must survive the failed generation")
		assert.Equal(t, jobReportPriorGeneratedAt, records.report.GeneratedAt.Time,
			"the prior generation timestamp must survive the failed generation")
	}

	t.Run("composition failure", func(t *testing.T) {
		composer, _, objects, records, svc := newPipeline()
		composer.err = fmt.Errorf(
			"compose job report for job %s: snapshot unavailable", jobReportTestJobID)

		assertPreserved(t, svc, records, objects, 0, 0)
	})

	t.Run("rendering failure", func(t *testing.T) {
		_, renderer, objects, records, svc := newPipeline()
		renderer.err = errors.New("gotenberg unavailable")

		assertPreserved(t, svc, records, objects, 0, 0)
	})

	t.Run("upload failure", func(t *testing.T) {
		_, _, objects, records, svc := newPipeline()
		objects.uploadErr = errors.New("bucket unavailable")

		assertPreserved(t, svc, records, objects, 0, 1)
	})

	t.Run("presigning failure after upload", func(t *testing.T) {
		_, _, objects, records, svc := newPipeline()
		objects.presignErr = errors.New("presigner unavailable")

		assertPreserved(t, svc, records, objects, 1, 1)
	})

	t.Run("publication failure", func(t *testing.T) {
		_, _, objects, records, svc := newPipeline()
		records.upsertErr = errors.New("database unavailable")

		assertPreserved(t, svc, records, objects, 1, 1)
	})
}

func TestJobReportPublicationGenerateValidatesInputsBeforeWork(t *testing.T) {
	tests := []struct {
		name      string
		jobID     string
		tenantID  string
		timeZone  string
		wantError error
	}{
		{name: "invalid timezone", jobID: jobReportTestJobID, tenantID: jobReportTestTenantID, timeZone: "Not/A_Zone", wantError: ErrValidation},
		{name: "Local timezone", jobID: jobReportTestJobID, tenantID: jobReportTestTenantID, timeZone: "Local", wantError: ErrValidation},
		{name: "invalid job id", jobID: "not-a-uuid", tenantID: jobReportTestTenantID, timeZone: "UTC", wantError: ErrNotFound},
		{name: "invalid tenant id", jobID: jobReportTestJobID, tenantID: "not-a-uuid", timeZone: "UTC", wantError: ErrNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			composer := &fakeJobReportComposer{composition: publicationTestComposition()}
			svc := newJobReportPublicationTestService(
				composer,
				&fakeJobReportPublicationRenderer{},
				&fakeJobReportPublicationObjects{},
				&fakeJobReportPublicationRecords{},
			)

			_, err := svc.Generate(context.Background(), test.jobID, test.tenantID, test.timeZone)

			require.ErrorIs(t, err, test.wantError)
			assert.Zero(t, composer.calls, "invalid input must not reach the snapshot")
		})
	}
}

func TestJobReportPublicationGenerateReportsVanishedJob(t *testing.T) {
	composer := &fakeJobReportComposer{composition: publicationTestComposition()}
	renderer := &fakeJobReportPublicationRenderer{result: &JobReportPDFRenderResult{
		Filename: "First-Last-job-report.pdf",
		PDF:      []byte("%PDF"),
	}}
	records := &fakeJobReportPublicationRecords{
		upsertErr: pgx.ErrNoRows,
	}
	svc := newJobReportPublicationTestService(
		composer, renderer, &fakeJobReportPublicationObjects{}, records,
	)

	_, err := svc.Generate(
		context.Background(), jobReportTestJobID, jobReportTestTenantID, "UTC",
	)

	require.ErrorIs(t, err, ErrNotFound,
		"a job deleted mid-generation must read as missing, not as a server error")
}

func TestJobReportPublicationGetCurrent(t *testing.T) {
	t.Run("without a report is not found", func(t *testing.T) {
		records := &fakeJobReportPublicationRecords{}
		svc := newJobReportPublicationTestService(
			&fakeJobReportComposer{}, &fakeJobReportPublicationRenderer{},
			&fakeJobReportPublicationObjects{}, records,
		)

		_, err := svc.GetCurrent(context.Background(), jobReportTestJobID, jobReportTestTenantID)

		require.ErrorIs(t, err, ErrNotFound)
		assert.Nil(t, records.report, "retrieval must not publish anything")
	})

	t.Run("returns the current report without regenerating", func(t *testing.T) {
		objects := &fakeJobReportPublicationObjects{}
		records := &fakeJobReportPublicationRecords{
			report: publicationTestPriorReport(),
		}
		svc := newJobReportPublicationTestService(
			&fakeJobReportComposer{}, &fakeJobReportPublicationRenderer{}, objects, records,
		)

		result, err := svc.GetCurrent(
			context.Background(), jobReportTestJobID, jobReportTestTenantID,
		)

		require.NoError(t, err)
		assert.Equal(t, "signed:job-reports/prior/report.pdf", result.URL)
		assert.Equal(t, "First-Last-job-report.pdf", result.Filename)
		assert.Equal(t, jobReportPriorGeneratedAt, result.GeneratedAt)
		assert.Equal(t, "job-reports/prior/report.pdf", records.report.ObjectKey,
			"retrieval must not rewrite the current-report record")
	})

	t.Run("presigning failure keeps the current report", func(t *testing.T) {
		objects := &fakeJobReportPublicationObjects{
			presignErr: errors.New("presigner unavailable"),
		}
		records := &fakeJobReportPublicationRecords{
			report: publicationTestPriorReport(),
		}
		svc := newJobReportPublicationTestService(
			&fakeJobReportComposer{}, &fakeJobReportPublicationRenderer{}, objects, records,
		)

		_, err := svc.GetCurrent(
			context.Background(), jobReportTestJobID, jobReportTestTenantID,
		)

		require.ErrorContains(t, err, "presign job report for job "+jobReportTestJobID)
		assert.Equal(t, "job-reports/prior/report.pdf", records.report.ObjectKey)
	})

	t.Run("another tenant's report is not found", func(t *testing.T) {
		foreignReport := publicationTestPriorReport()
		foreignReport.TenantID = pgtype.UUID{Bytes: uuid.MustParse(jobReportTestOtherID), Valid: true}
		records := &fakeJobReportPublicationRecords{report: foreignReport}
		svc := newJobReportPublicationTestService(
			&fakeJobReportComposer{}, &fakeJobReportPublicationRenderer{},
			&fakeJobReportPublicationObjects{}, records,
		)

		_, err := svc.GetCurrent(
			context.Background(), jobReportTestJobID, jobReportTestTenantID,
		)

		require.ErrorIs(t, err, ErrNotFound)
	})
}
