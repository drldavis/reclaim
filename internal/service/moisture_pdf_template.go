package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	"time"
	"unicode"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	missingMoisturePDFValue   = "—"
	maxMoistureFilenameRunes  = 80
	moisturePDFEntriesPerPage = 3
)

type moisturePDFData struct {
	InsuredName     string
	PropertyAddress string
	ClaimNumber     string
	WaterCategory   string
	GeneratedDate   string
	Pages           []moisturePDFPage
}

type moisturePDFPage struct {
	PageBreakBefore bool
	Entries         []moisturePDFEntry
}

type moisturePDFEntry struct {
	LoggedDate string
	Rows       []moisturePDFRow
}

type moisturePDFRow struct {
	Location         string
	RelativeHumidity string
	Temperature      string
	GPP              string
}

var moisturePDFTemplate = template.Must(template.New("moisture-pdf").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<style>
  @page { margin: 0.6in 0.5in 0.8in; }
  body { font-family: Helvetica, Arial, sans-serif; color: #1a1a1a; font-size: 11px; }
  h1 { font-size: 22px; margin: 0 0 3px; }
  .subtitle { color: #666; margin: 0 0 18px; }
  .job-details { display: grid; grid-template-columns: 1fr 1fr; gap: 7px 24px;
    border: 1px solid #b8b8b8; padding: 12px 14px; margin-bottom: 18px; }
  .field-label { color: #666; font-size: 9px; text-transform: uppercase; letter-spacing: 0.05em; }
  .field-value { font-size: 12px; margin-top: 2px; }
  .entry { break-inside: avoid-page; page-break-inside: avoid; margin: 0 0 18px; }
  h2 { font-size: 14px; margin: 0 0 6px; }
  .page-break { break-before: page; page-break-before: always; }
  table { width: 100%; border-collapse: collapse; }
  thead { display: table-header-group; }
  tr { break-inside: avoid; page-break-inside: avoid; }
  th, td { border: 1px solid #777; padding: 6px 7px; }
  th { background: #efefef; text-align: left; font-size: 10px; }
  th:not(:first-child), td:not(:first-child) { text-align: right; }
  td:first-child { width: 34%; }
</style>
</head>
<body>
  <h1>Daily Moisture Log</h1>
  <p class="subtitle">Generated {{.GeneratedDate}}</p>

  <div class="job-details">
    <div><div class="field-label">Insured</div><div class="field-value">{{.InsuredName}}</div></div>
    <div><div class="field-label">Property Address</div><div class="field-value">{{.PropertyAddress}}</div></div>
    <div><div class="field-label">Claim #</div><div class="field-value">{{.ClaimNumber}}</div></div>
    <div><div class="field-label">Water Category</div><div class="field-value">{{.WaterCategory}}</div></div>
  </div>

  {{range .Pages}}
  <div class="entry-page{{if .PageBreakBefore}} page-break{{end}}">
  {{range .Entries}}
    <div class="entry">
      <h2>{{.LoggedDate}}</h2>
      <table>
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

var moisturePDFFooterTemplate = template.Must(template.New("moisture-footer").Parse(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family: Helvetica, Arial, sans-serif; font-size: 10px; color: #333; margin: 0;">
  <div style="width: 100%; text-align: center;">Page <span class="pageNumber"></span> of <span class="totalPages"></span></div>
</body>
</html>`))

func buildMoisturePDFData(
	job *store.Job,
	entries []DailyMoistureEntry,
	generatedAt time.Time,
) moisturePDFData {
	// Keeping each three-entry group together avoids Chromium splitting a date
	// heading from its readings table while still producing a dense report.
	pageCount := (len(entries) + moisturePDFEntriesPerPage - 1) / moisturePDFEntriesPerPage
	pages := make([]moisturePDFPage, 0, pageCount)
	for index, entry := range entries {
		if index%moisturePDFEntriesPerPage == 0 {
			pages = append(pages, moisturePDFPage{PageBreakBefore: index > 0})
		}
		page := &pages[len(pages)-1]
		page.Entries = append(page.Entries, moisturePDFEntry{
			LoggedDate: formatMoisturePDFDate(entry.LoggedDate),
			Rows:       moisturePDFRows(entry.Readings),
		})
	}

	return moisturePDFData{
		InsuredName:     moisturePDFDisplayText(moisturePDFInsuredName(job)),
		PropertyAddress: moisturePDFJobField(job.PropertyAddress),
		ClaimNumber:     moisturePDFJobField(job.ClaimNumber),
		WaterCategory:   moisturePDFWaterCategory(job),
		GeneratedDate:   generatedAt.Format("January 2, 2006"),
		Pages:           pages,
	}
}

func moisturePDFRows(readings DailyMoistureReadings) []moisturePDFRow {
	return []moisturePDFRow{
		moisturePDFRowFromValues("Affected Area", readings.AffectedArea),
		moisturePDFRowFromValues("Unaffected Area", readings.UnaffectedArea),
		moisturePDFRowFromValues("Outdoors", readings.Outdoors),
		moisturePDFRowFromValues("Dehumidifier 1", readings.Dehumidifier1),
		moisturePDFRowFromValues("Dehumidifier 2", readings.Dehumidifier2),
		moisturePDFRowFromValues("AC Unit", readings.ACUnit),
	}
}

func moisturePDFRowFromValues(location string, values MoistureReadingValues) moisturePDFRow {
	return moisturePDFRow{
		Location:         location,
		RelativeHumidity: moisturePDFNumber(values.RelativeHumidity),
		Temperature:      moisturePDFNumber(values.Temperature),
		GPP:              moisturePDFNumber(values.GPP),
	}
}

func moisturePDFNumber(number *json.Number) string {
	if number == nil {
		return missingMoisturePDFValue
	}
	return number.String()
}

func moisturePDFDisplayText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return missingMoisturePDFValue
	}
	return value
}

func moisturePDFJobField(value pgtype.Text) string {
	if !value.Valid {
		return missingMoisturePDFValue
	}
	return moisturePDFDisplayText(value.String)
}

func moisturePDFInsuredName(job *store.Job) string {
	names := make([]string, 0, 2)
	if job.InsuredFirstName.Valid && strings.TrimSpace(job.InsuredFirstName.String) != "" {
		names = append(names, strings.TrimSpace(job.InsuredFirstName.String))
	}
	if job.InsuredLastName.Valid && strings.TrimSpace(job.InsuredLastName.String) != "" {
		names = append(names, strings.TrimSpace(job.InsuredLastName.String))
	}
	return strings.Join(names, " ")
}

func moisturePDFWaterCategory(job *store.Job) string {
	if !job.WaterCategory.Valid {
		return "Not specified"
	}
	switch job.WaterCategory.String {
	case "cat_1":
		return "CAT 1"
	case "cat_2":
		return "CAT 2"
	case "cat_3":
		return "CAT 3"
	case "mold":
		return "MOLD"
	default:
		return moisturePDFDisplayText(job.WaterCategory.String)
	}
}

func formatMoisturePDFDate(value string) string {
	date, err := time.Parse(moistureLogDateLayout, value)
	if err != nil {
		return value
	}
	return date.Format("January 2, 2006")
}

func renderMoisturePDFHTML(data moisturePDFData) (string, error) {
	var buffer bytes.Buffer
	if err := moisturePDFTemplate.Execute(&buffer, data); err != nil {
		return "", fmt.Errorf("execute moisture PDF template: %w", err)
	}
	return buffer.String(), nil
}

func renderMoisturePDFFooter() (string, error) {
	var buffer bytes.Buffer
	if err := moisturePDFFooterTemplate.Execute(&buffer, nil); err != nil {
		return "", fmt.Errorf("execute moisture PDF footer template: %w", err)
	}
	return buffer.String(), nil
}

func moisturePDFFilename(job *store.Job, jobID string) string {
	component := moistureFilenameComponent(moisturePDFInsuredName(job))
	if component == "" {
		component = "job-" + jobID[:8]
	}
	return component + "-moisture-log.pdf"
}

func moistureFilenameComponent(value string) string {
	component := make([]rune, 0, len(value))
	pendingSeparator := false
	for _, character := range strings.TrimSpace(value) {
		switch {
		case unicode.IsLetter(character) || unicode.IsDigit(character):
			if pendingSeparator && len(component) > 0 && len(component) < maxMoistureFilenameRunes {
				component = append(component, '-')
			}
			pendingSeparator = false
			if len(component) < maxMoistureFilenameRunes {
				component = append(component, character)
			}
		case unicode.IsSpace(character) || character == '-' || character == '_':
			pendingSeparator = len(component) > 0
		}
	}
	return strings.TrimRight(string(component), "-")
}
