package service

import (
	"bytes"
	"fmt"
	"html/template"
)

const (
	jobReportPhotosPerPage    = 4
	jobReportPDFPageMargin    = "0.75in"
	jobReportPDFBodyFontSize  = "11px"
	jobReportPDFTitleFontSize = "22px"
)

// jobReportPDFData is the template-facing view of a JobReportComposition.
type jobReportPDFData struct {
	TenantName  string
	GeneratedAt string
	JobDetails  jobReportPDFJobDetails
	DemoSheet   jobReportPDFDemoSheet
	Photos      *jobReportPDFPhotos
	Humidity    *jobReportPDFHumidity
}

type jobReportPDFJobDetails JobReportJobDetails

type jobReportPDFDemoSheet struct {
	IsEmpty       bool
	JobLevelItems []jobReportPDFLineItem
	Rooms         []jobReportPDFRoom
}

type jobReportPDFRoom struct {
	Name    string
	IsEmpty bool
	Items   []jobReportPDFLineItem
}

type jobReportPDFLineItem JobReportLineItem

type jobReportPDFPhotos struct {
	Count int
	Pages []jobReportPDFPhotoPage
}

type jobReportPDFPhotoPage struct {
	PageBreakBefore bool
	Photos          []jobReportPDFPhoto
}

type jobReportPDFPhoto struct {
	Src      template.URL
	Sequence int
	Caption  string
	RoomName string
	Date     string
}

type jobReportPDFHumidity struct {
	Count   int
	Entries []jobReportPDFHumidityEntry
}

type jobReportPDFHumidityEntry struct {
	LoggedDate string
	Rows       []jobReportPDFHumidityRow
}

type jobReportPDFHumidityRow JobReportHumidityRow

var jobReportPDFTemplateTmpl = template.Must(template.New("job-report").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<style>
  @page { size: letter portrait; margin: {{.PageMargin}}; }
  body { font-family: Helvetica, Arial, sans-serif; color: #1a1a1a; font-size: {{.BodyFontSize}}; line-height: 1.35; margin: 0; }
  h1 { font-size: {{.TitleFontSize}}; margin: 0 0 4px; }
  h2 { font-size: 18px; border-bottom: 2px solid #1a1a1a; padding-bottom: 4px; margin: 0 0 14px; }
  h3 { font-size: 14px; margin: 0 0 6px; }
  .subtitle { color: #666; margin: 0 0 18px; }
  .page-break { break-before: page; page-break-before: always; }
  .section { break-inside: avoid-page; page-break-inside: avoid; margin-bottom: 18px; }

  .cover { padding-top: 12px; }
  .branding { font-size: 16px; font-weight: bold; color: #333; margin-bottom: 24px; }
  .job-details-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px 24px;
    border: 1px solid #ddd; border-radius: 6px; padding: 16px; }
  .field { padding: 2px 0; }
  .field .label { color: #666; font-size: 9px; text-transform: uppercase; letter-spacing: 0.05em; }
  .field .value { font-size: 12px; }

  .demo-table { width: 100%; border-collapse: collapse; }
  .demo-table td { padding: 6px 8px; border-bottom: 1px solid #eee; vertical-align: top; }
  .demo-table td.value { text-align: right; white-space: nowrap; width: 200px; }
  .demo-table tr { break-inside: avoid; }
  .empty { color: #999; font-style: italic; padding: 4px 8px; }
  .room { margin-bottom: 18px; }
  .room h3 { border-bottom: 1px solid #ccc; padding-bottom: 3px; }

  /* The heading and four photo cells must fit within the 9.5in printable page height. */
  .photo-heading { break-after: avoid-page; page-break-after: avoid; }
  .photo-page { break-inside: avoid-page; page-break-inside: avoid; }
  .photo-grid { display: grid; grid-template-columns: repeat(2, 1fr); grid-template-rows: repeat(2, 1fr); gap: 14px; height: 8.75in; }
  .photo-cell { display: flex; flex-direction: column; height: 100%; border: 1px solid #ddd; border-radius: 4px; padding: 6px; }
  .photo-cell img { flex: 1; min-height: 0; width: 100%; object-fit: contain; }
  .photo-caption { height: 18px; line-height: 18px; font-size: 10px; color: #666; text-align: center;
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis; margin-top: 4px; }
  .photo-group { font-size: 9px; color: #666; margin-bottom: 4px; }

  .humidity-entry { break-inside: avoid-page; page-break-inside: avoid; margin-bottom: 18px; }
  .humidity-table { width: 100%; border-collapse: collapse; }
  .humidity-table thead { display: table-header-group; }
  .humidity-table tr { break-inside: avoid; }
  .humidity-table th, .humidity-table td { border: 1px solid #777; padding: 6px 7px; }
  .humidity-table th { background: #efefef; text-align: left; font-size: 10px; }
  .humidity-table th:not(:first-child), .humidity-table td:not(:first-child) { text-align: right; }
  .humidity-table td:first-child { width: 34%; }
</style>
</head>
<body>
  <div class="cover">
    {{if .Data.TenantName}}<div class="branding">{{.Data.TenantName}}</div>{{end}}
    <h1>Job Report</h1>
    <p class="subtitle">Generated {{.Data.GeneratedAt}}</p>

    <div class="job-details-grid">
      <div class="field"><div class="label">Insured</div><div class="value">{{or .Data.JobDetails.InsuredName "—"}}</div></div>
      <div class="field"><div class="label">Insured Phone</div><div class="value">{{or .Data.JobDetails.InsuredPhone "—"}}</div></div>
      <div class="field"><div class="label">Insured Email</div><div class="value">{{or .Data.JobDetails.InsuredEmail "—"}}</div></div>
      <div class="field"><div class="label">Property Address</div><div class="value">{{or .Data.JobDetails.PropertyAddress "—"}}</div></div>
      <div class="field"><div class="label">Insurance Company</div><div class="value">{{or .Data.JobDetails.InsuranceCompany "—"}}</div></div>
      <div class="field"><div class="label">Claim #</div><div class="value">{{or .Data.JobDetails.ClaimNumber "—"}}</div></div>
      <div class="field"><div class="label">Policy #</div><div class="value">{{or .Data.JobDetails.PolicyNumber "—"}}</div></div>
      <div class="field"><div class="label">Adjuster Name</div><div class="value">{{or .Data.JobDetails.AdjusterName "—"}}</div></div>
      <div class="field"><div class="label">Adjuster Phone</div><div class="value">{{or .Data.JobDetails.AdjusterPhone "—"}}</div></div>
      <div class="field"><div class="label">Date of Loss</div><div class="value">{{or .Data.JobDetails.DateOfLoss "—"}}</div></div>
      <div class="field"><div class="label">Date Started</div><div class="value">{{or .Data.JobDetails.DateStarted "—"}}</div></div>
      <div class="field"><div class="label">Status</div><div class="value">{{or .Data.JobDetails.Status "—"}}</div></div>
      <div class="field"><div class="label">Water Category</div><div class="value">{{or .Data.JobDetails.WaterCategory "—"}}</div></div>
      <div class="field" style="grid-column: 1 / -1;"><div class="label">Rooms</div><div class="value">{{or .Data.JobDetails.RoomNames "—"}}</div></div>
    </div>
  </div>

  <div class="section">
    <h2>Demo Sheet</h2>
    <p class="subtitle">Demolition scope &amp; quantities</p>

    {{if .Data.DemoSheet.IsEmpty}}
    <p class="empty">No scope items recorded.</p>
    {{end}}

    {{if .Data.DemoSheet.JobLevelItems}}
    <div class="room">
      <h3>Job-Level Items</h3>
      <table class="demo-table">
        {{range .Data.DemoSheet.JobLevelItems}}<tr><td>{{.Name}}</td><td class="value">{{or .Value "—"}}</td></tr>{{end}}
      </table>
    </div>
    {{end}}

    {{range .Data.DemoSheet.Rooms}}
    <div class="room">
      <h3>{{.Name}}</h3>
      {{if .IsEmpty}}
      <p class="empty">No items recorded.</p>
      {{else}}
      <table class="demo-table">
        {{range .Items}}<tr><td>{{.Name}}</td><td class="value">{{or .Value "—"}}</td></tr>{{end}}
      </table>
      {{end}}
    </div>
    {{end}}
  </div>

  {{if .Data.Photos}}
  <div class="section page-break">
    <h2 class="photo-heading">Photos ({{.Data.Photos.Count}})</h2>
    {{range .Data.Photos.Pages}}
    <div class="photo-page{{if .PageBreakBefore}} page-break{{end}}">
      <div class="photo-grid">
        {{range .Photos}}
        <div class="photo-cell">
          <div class="photo-group">{{.RoomName}} · {{.Date}}</div>
          <img src="{{.Src}}" alt="{{.Caption}}">
          <div class="photo-caption">{{.Caption}}</div>
        </div>
        {{end}}
      </div>
    </div>
    {{end}}
  </div>
  {{end}}

  {{if .Data.Humidity}}
  <div class="section page-break">
    <h2>Daily Humidity Readings ({{.Data.Humidity.Count}})</h2>
    {{range .Data.Humidity.Entries}}
    <div class="humidity-entry">
      <h3>{{.LoggedDate}}</h3>
      <table class="humidity-table">
        <thead><tr><th>Location</th><th>RH (%)</th><th>Temperature (°F)</th><th>GPP</th></tr></thead>
        <tbody>
        {{range .Rows}}<tr><td>{{.Location}}</td><td>{{.RelativeHumidity}}</td><td>{{.Temperature}}</td><td>{{.GPP}}</td></tr>{{end}}
        </tbody>
      </table>
    </div>
    {{end}}
  </div>
  {{end}}
</body>
</html>`))

var jobReportPDFFooterTemplateTmpl = template.Must(template.New("job-report-footer").Parse(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8">
<style>
  body { font-family: Helvetica, Arial, sans-serif; font-size: 10px; color: #666; margin: 0; }
  .footer-row { width: 100%; display: flex; align-items: center; }
  .footer-company { text-align: left; }
  .footer-page { margin-left: auto; text-align: right; }
</style>
</head>
<body>
  <div class="footer-row">
    {{if .TenantName}}<div class="footer-company">{{.TenantName}}</div>{{end}}
    <div class="footer-page">Page <span class="pageNumber"></span> of <span class="totalPages"></span></div>
  </div>
</body>
</html>`))

// jobReportPDFTemplateParams carries the composition data plus layout constants so the
// template can reference them without hard-coding values in two places.
type jobReportPDFTemplateParams struct {
	PageMargin    string
	BodyFontSize  string
	TitleFontSize string
	Data          *jobReportPDFData
}

func renderJobReportPDFHTML(data *jobReportPDFData) (string, error) {
	params := jobReportPDFTemplateParams{
		PageMargin:    jobReportPDFPageMargin,
		BodyFontSize:  jobReportPDFBodyFontSize,
		TitleFontSize: jobReportPDFTitleFontSize,
		Data:          data,
	}
	var buf bytes.Buffer
	if err := jobReportPDFTemplateTmpl.Execute(&buf, params); err != nil {
		return "", fmt.Errorf("execute job report PDF template: %w", err)
	}
	return buf.String(), nil
}

// jobReportPDFFooterParams carries the tenant display name into the footer
// template. A blank name omits the footer company branding entirely.
type jobReportPDFFooterParams struct {
	TenantName string
}

func renderJobReportPDFFooter(tenantName string) (string, error) {
	var buf bytes.Buffer
	params := jobReportPDFFooterParams{TenantName: tenantName}
	if err := jobReportPDFFooterTemplateTmpl.Execute(&buf, params); err != nil {
		return "", fmt.Errorf("execute job report PDF footer template: %w", err)
	}
	return buf.String(), nil
}
