package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/drldavis/reclaim/internal/objectstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeJobReportImageSource struct {
	images map[string][]byte
}

func (f *fakeJobReportImageSource) Get(_ context.Context, key string) (io.ReadCloser, error) {
	body, ok := f.images[key]
	if !ok {
		return nil, fmt.Errorf("%w: %s", objectstore.ErrObjectNotFound, key)
	}
	return io.NopCloser(strings.NewReader(string(body))), nil
}

type fakeJobReportPDFRenderer struct {
	html       string
	footerHTML string
	pdf        []byte
	err        error
	calls      int
}

func (f *fakeJobReportPDFRenderer) RenderWithFooter(_ context.Context, html, footerHTML string) ([]byte, error) {
	f.calls++
	f.html = html
	f.footerHTML = footerHTML
	return f.pdf, f.err
}

func TestJobReportPDFRenderPopulatedSections(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF-renderer-pdf")}
	imageSource := &fakeJobReportImageSource{images: map[string][]byte{
		"photo1.jpg": []byte("jpeg-bytes-1"),
		"photo2.jpg": []byte("jpeg-bytes-2"),
	}}
	svc := NewJobReportPDFService(imageSource, renderer)

	composition := fullJobReportComposition()
	result, err := svc.Render(context.Background(), composition)

	require.NoError(t, err)
	assert.Equal(t, "First-Last-job-report.pdf", result.Filename)
	assert.Equal(t, []byte("%PDF-renderer-pdf"), result.PDF)
	assert.Equal(t, 1, renderer.calls)

	html := renderer.html
	assert.Contains(t, html, "Acme Restoration")
	assert.Contains(t, html, "First Last")
	assert.Contains(t, html, "555-0100")
	assert.Contains(t, html, "first@example.com")
	assert.Contains(t, html, "123 Main St")
	assert.Contains(t, html, "InsureCo")
	assert.Contains(t, html, "POL-123")
	assert.Contains(t, html, "CLM-456")
	assert.Contains(t, html, "Jane Doe")
	assert.Contains(t, html, "555-1234")
	assert.Contains(t, html, "August 1, 2026")
	assert.Contains(t, html, "August 5, 2026")
	assert.Contains(t, html, "Completed")
	assert.Contains(t, html, "CAT 2")
	assert.Contains(t, html, "Living Room, Kitchen")

	assert.Contains(t, html, "Demo Sheet")
	assert.Contains(t, html, "Carpet</td>")
	assert.Contains(t, html, ">24<")
	assert.Contains(t, html, "After Hours</td>")
	assert.Contains(t, html, "Living Room</h3>")
	assert.Contains(t, html, "Kitchen</h3>")
	assert.NotContains(t, html, "No scope items recorded.")
	assert.NotContains(t, html, "No items recorded.")

	assert.Contains(t, html, `<h2 class="photo-heading">Photos (2)</h2>`)
	assert.Contains(t, html, "data:image/jpeg;base64,")
	assert.Contains(t, html, "Photo 1")
	assert.Contains(t, html, "Photo 2")
	assert.NotContains(t, html, "Photo 1 —")
	assert.NotContains(t, html, "Photo 2 —")

	assert.Contains(t, html, "Daily Humidity Readings (1)</h2>")
	assert.Contains(t, html, "August 14, 2026</h3>")
	assert.Contains(t, html, "<td>Affected Area</td><td>55</td>")

	assert.Contains(t, renderer.footerHTML, `class="footer-company"`)
	assert.Contains(t, renderer.footerHTML, `class="footer-page"`)
	assert.Contains(t, renderer.footerHTML, `class="pageNumber"`)
	assert.Contains(t, renderer.footerHTML, `class="totalPages"`)
	assert.Contains(t, renderer.footerHTML, "Acme Restoration")
}

func TestJobReportPDFRenderFooterTenantLeftPageCountRight(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	_, err := svc.Render(context.Background(), baseJobReportComposition())
	require.NoError(t, err)

	footer := renderer.footerHTML
	tenantIndex := strings.Index(footer, `<div class="footer-company">Acme Restoration</div>`)
	pageIndex := strings.Index(footer, `class="footer-page"`)
	require.GreaterOrEqual(t, tenantIndex, 0)
	require.GreaterOrEqual(t, pageIndex, 0)
	assert.Less(t, tenantIndex, pageIndex)
	assert.Contains(t, footer, `Page <span class="pageNumber"></span> of <span class="totalPages"></span>`)
}

func TestJobReportPDFRenderPhotosLabelOnlySequence(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{images: map[string][]byte{
		"photo1.jpg": []byte("jpeg-bytes-1"),
		"photo2.jpg": []byte("jpeg-bytes-2"),
	}}, renderer)

	_, err := svc.Render(context.Background(), fullJobReportComposition())
	require.NoError(t, err)

	html := renderer.html
	photosStart := strings.Index(html, "Photos (2)</h2>")
	photosEnd := strings.Index(html, "Daily Humidity Readings")
	require.GreaterOrEqual(t, photosStart, 0)
	require.Greater(t, photosEnd, photosStart)
	photosSection := html[photosStart:photosEnd]

	assert.Contains(t, photosSection, `alt="Photo 1"`)
	assert.Contains(t, photosSection, `alt="Photo 2"`)
	assert.Contains(t, photosSection, `<div class="photo-caption">Photo 1</div>`)
	assert.Contains(t, photosSection, `<div class="photo-caption">Photo 2</div>`)

	// Room/date context is separate from the sequence-only image labels.
	assert.Contains(t, photosSection, `<div class="photo-group">Kitchen · August 4, 2026</div>`)
	assert.Contains(t, photosSection, `<div class="photo-group">Bath · August 4, 2026</div>`)
	assert.NotContains(t, photosSection, "Photo 1 — Kitchen")
}

func TestJobReportPDFRenderHumidityHeadingIncludesRenderedCount(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.HumidityReadings = &JobReportHumidityReadings{
		Count: 2,
		Entries: []JobReportHumidityEntry{
			{
				LoggedDate: "August 13, 2026",
				Rows:       []JobReportHumidityRow{{Location: "Affected Area", RelativeHumidity: "50", Temperature: "—", GPP: "—"}},
			},
			{
				LoggedDate: "August 14, 2026",
				Rows:       []JobReportHumidityRow{{Location: "Affected Area", RelativeHumidity: "55", Temperature: "—", GPP: "—"}},
			},
		},
	}

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.Contains(t, renderer.html, "Daily Humidity Readings (2)</h2>")
}

func TestJobReportPDFRenderEmptyDemoSheet(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.DemoSheet.IsEmpty = true
	composition.DemoSheet.JobLevelItems = nil
	composition.DemoSheet.Rooms = []JobReportRoom{
		{Name: "Empty Room", IsEmpty: true, Items: nil},
	}

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	html := renderer.html
	assert.Contains(t, html, `<p class="empty">No scope items recorded.</p>`)
	assert.Contains(t, html, `<p class="empty">No items recorded.</p>`)
	assert.NotContains(t, html, "Job-Level Items</h3>")
}

func TestJobReportPDFRenderSectionOrdering(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{images: map[string][]byte{
		"photo1.jpg": []byte("jpeg-bytes-1"),
		"photo2.jpg": []byte("jpeg-bytes-2"),
	}}, renderer)

	composition := fullJobReportComposition()
	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	html := renderer.html
	demoIndex := strings.Index(html, "Demo Sheet</h2>")
	photosIndex := strings.Index(html, "Photos (2)</h2>")
	humidityIndex := strings.Index(html, "Daily Humidity Readings (1)</h2>")

	require.Greater(t, demoIndex, 0)
	require.Greater(t, photosIndex, demoIndex)
	require.Greater(t, humidityIndex, photosIndex)
}

func TestJobReportPDFRenderLayoutInputs(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	_, err := svc.Render(context.Background(), baseJobReportComposition())
	require.NoError(t, err)

	html := renderer.html
	assert.Contains(t, html, "size: letter portrait")
	assert.Contains(t, html, "grid-template-columns: repeat(2, 1fr)")
	assert.Contains(t, html, "grid-template-rows: repeat(2, 1fr)")
	assert.Contains(t, html, "object-fit: contain")
	assert.Contains(t, html, "<div class=\"section\">\n    <h2>Demo Sheet</h2>",
		"the compact report header and Demo Sheet must share the first page")
	assert.NotContains(t, html, "<div class=\"section page-break\">\n    <h2>Demo Sheet</h2>")
}

func TestJobReportPDFRenderBranding(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.TenantName = "Restoration Experts LLC"
	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.Contains(t, renderer.html, "<div class=\"branding\">Restoration Experts LLC</div>")
	assert.Contains(t, renderer.footerHTML, "Restoration Experts LLC")
}

func TestJobReportPDFRenderOmitsBrandingWhenTenantNameBlank(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.TenantName = "   "
	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.NotContains(t, renderer.html, "class=\"branding\"")
	assert.NotContains(t, renderer.footerHTML, "class=\"footer-company\"")
	assert.Contains(t, renderer.footerHTML, `Page <span class="pageNumber"></span> of <span class="totalPages"></span>`)
}

func TestJobReportPDFRenderFilenameFallback(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.Filename = "job-11111111-job-report.pdf"
	result, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)
	assert.Equal(t, "job-11111111-job-report.pdf", result.Filename)
}

func TestJobReportPDFRenderOmitsOptionalSections(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.Photos = nil
	composition.HumidityReadings = nil

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.NotContains(t, renderer.html, `class="photo-heading">Photos`)
	assert.NotContains(t, renderer.html, "<h2>Daily Humidity Readings")
}

func TestJobReportPDFRenderHTMLEscapesUserContent(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.TenantName = "<Alert> & Co"
	composition.JobDetails.InsuredName = "<First> & Last"
	composition.JobDetails.PropertyAddress = "1 <Main> & Oak"

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.Contains(t, renderer.html, "&lt;Alert&gt; &amp; Co")
	assert.Contains(t, renderer.html, "&lt;First&gt; &amp; Last")
	assert.Contains(t, renderer.html, "1 &lt;Main&gt; &amp; Oak")
	assert.Contains(t, renderer.footerHTML, "&lt;Alert&gt; &amp; Co")
	assert.NotContains(t, renderer.html, "<Alert>")
	assert.NotContains(t, renderer.html, "<First>")
	assert.NotContains(t, renderer.html, "<Main>")
}

func TestJobReportPDFRenderPreservesNumericZero(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.HumidityReadings = &JobReportHumidityReadings{
		Count: 1,
		Entries: []JobReportHumidityEntry{
			{
				LoggedDate: "August 14, 2026",
				Rows: []JobReportHumidityRow{
					{Location: "Affected Area", RelativeHumidity: "0", Temperature: "—", GPP: "0"},
				},
			},
		},
	}

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	assert.Contains(t, renderer.html, "<td>Affected Area</td><td>0</td><td>—</td><td>0</td>")
}

func TestJobReportPDFRenderPhotosFourPerPage(t *testing.T) {
	images := map[string][]byte{}
	photos := make([]JobReportPhoto, 5)
	for i := 0; i < 5; i++ {
		key := fmt.Sprintf("photo-%d.jpg", i)
		images[key] = []byte("jpeg")
		photos[i] = JobReportPhoto{ObjectKey: key, ContentType: "image/jpeg", Sequence: i + 1}
	}

	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{images: images}, renderer)

	composition := baseJobReportComposition()
	composition.Photos = &JobReportPhotos{
		Count:  5,
		Groups: []JobReportPhotoGroup{{RoomName: "Room", Date: "August 4, 2026", Photos: photos}},
	}

	_, err := svc.Render(context.Background(), composition)
	require.NoError(t, err)

	// Five photos should create two photo pages.
	assert.Equal(t, 2, strings.Count(renderer.html, "class=\"photo-page"))
	// The second photo page should request a page break.
	assert.Contains(t, renderer.html, "photo-page page-break")
}

func TestJobReportPDFRenderMissingPhotoObjectFails(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	composition := baseJobReportComposition()
	composition.Photos = &JobReportPhotos{
		Count: 1,
		Groups: []JobReportPhotoGroup{{
			RoomName: "Room",
			Date:     "August 4, 2026",
			Photos:   []JobReportPhoto{{ObjectKey: "missing.jpg", ContentType: "image/jpeg", Sequence: 1}},
		}},
	}

	_, err := svc.Render(context.Background(), composition)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Zero(t, renderer.calls)
}

func TestJobReportPDFRenderPropagatesRendererError(t *testing.T) {
	renderErr := errors.New("renderer unavailable")
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF"), err: renderErr}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	_, err := svc.Render(context.Background(), baseJobReportComposition())
	require.ErrorIs(t, err, renderErr)
}

func TestJobReportPDFRenderRejectsNilComposition(t *testing.T) {
	renderer := &fakeJobReportPDFRenderer{pdf: []byte("%PDF")}
	svc := NewJobReportPDFService(&fakeJobReportImageSource{}, renderer)

	_, err := svc.Render(context.Background(), nil)
	require.ErrorIs(t, err, ErrValidation)
}

// baseJobReportComposition returns a composition with populated Job details
// and Demo Sheet but no optional sections.
func baseJobReportComposition() *JobReportComposition {
	return &JobReportComposition{
		JobID:            "11111111-1111-1111-1111-111111111111",
		Filename:         "First-Last-job-report.pdf",
		TenantName:       "Acme Restoration",
		GeneratedAt:      time.Date(2026, 9, 1, 18, 30, 0, 0, time.UTC),
		GeneratedAtLocal: "Sep 1, 2026 6:30 PM UTC",
		JobDetails: JobReportJobDetails{
			InsuredName:      "First Last",
			InsuredPhone:     "555-0100",
			InsuredEmail:     "first@example.com",
			PropertyAddress:  "123 Main St",
			InsuranceCompany: "InsureCo",
			PolicyNumber:     "POL-123",
			ClaimNumber:      "CLM-456",
			AdjusterName:     "Jane Doe",
			AdjusterPhone:    "555-1234",
			DateOfLoss:       "August 1, 2026",
			DateStarted:      "August 5, 2026",
			Status:           "Completed",
			WaterCategory:    "CAT 2",
			RoomNames:        "Living Room, Kitchen",
		},
		DemoSheet: JobReportDemoSheet{
			IsEmpty: false,
			JobLevelItems: []JobReportLineItem{
				{Name: "After Hours", Value: "After Hours"},
			},
			Rooms: []JobReportRoom{
				{Name: "Living Room", IsEmpty: false, Items: []JobReportLineItem{{Name: "Carpet", Value: "24"}}},
				{Name: "Kitchen", IsEmpty: false, Items: []JobReportLineItem{{Name: "Drywall", Value: "12"}}},
			},
		},
		Photos:           nil,
		HumidityReadings: nil,
	}
}

// fullJobReportComposition returns a composition with every section populated.
func fullJobReportComposition() *JobReportComposition {
	composition := baseJobReportComposition()
	composition.Photos = &JobReportPhotos{
		Count: 2,
		Groups: []JobReportPhotoGroup{
			{RoomName: "Kitchen", Date: "August 4, 2026", Photos: []JobReportPhoto{
				{ObjectKey: "photo1.jpg", ContentType: "image/jpeg", Sequence: 1},
			}},
			{RoomName: "Bath", Date: "August 4, 2026", Photos: []JobReportPhoto{
				{ObjectKey: "photo2.jpg", ContentType: "image/jpeg", Sequence: 2},
			}},
		},
	}
	composition.HumidityReadings = &JobReportHumidityReadings{
		Count: 1,
		Entries: []JobReportHumidityEntry{
			{
				LoggedDate: "August 14, 2026",
				Rows: []JobReportHumidityRow{
					{Location: "Affected Area", RelativeHumidity: "55", Temperature: "—", GPP: "—"},
					{Location: "Unaffected Area", RelativeHumidity: "—", Temperature: "—", GPP: "—"},
					{Location: "Outdoors", RelativeHumidity: "—", Temperature: "—", GPP: "—"},
					{Location: "Dehumidifier 1", RelativeHumidity: "—", Temperature: "—", GPP: "—"},
					{Location: "Dehumidifier 2", RelativeHumidity: "—", Temperature: "—", GPP: "—"},
					{Location: "AC Unit", RelativeHumidity: "—", Temperature: "—", GPP: "—"},
				},
			},
		},
	}
	return composition
}
