package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"

	"github.com/drldavis/reclaim/internal/store"
)

// jobLevelKey is the sentinel key in line_items.quantities for items not tied to a room.
const jobLevelKey = "job"

type pdfRoom struct {
	Name  string
	Items []pdfItem
}

type pdfItem struct {
	Name     string
	Quantity string
}

type pdfData struct {
	InsuredName      string
	PropertyAddress  string
	ClaimNumber      string
	PolicyNumber     string
	InsuranceCompany string
	AdjusterName     string
	AdjusterPhone    string
	DateOfLoss       string
	DateStarted      string
	GeneratedAt      string
	Rooms            []pdfRoom
	JobItems         []pdfItem
}

var pdfTemplate = template.Must(template.New("pdf").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<style>
  @page { margin: 0.75in; }
  body { font-family: Helvetica, Arial, sans-serif; color: #1a1a1a; font-size: 12px; }
  h1 { font-size: 20px; margin: 0 0 2px; }
  .subtitle { color: #666; margin: 0 0 20px; }
  .header-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 4px 24px; margin-bottom: 24px;
    border: 1px solid #ddd; border-radius: 6px; padding: 12px 16px; }
  .field { padding: 2px 0; }
  .field .label { color: #666; font-size: 10px; text-transform: uppercase; letter-spacing: 0.05em; }
  .field .value { font-size: 13px; }
  h2 { font-size: 14px; border-bottom: 2px solid #1a1a1a; padding-bottom: 4px; margin: 20px 0 8px; }
  table { width: 100%; border-collapse: collapse; }
  td { padding: 5px 8px; border-bottom: 1px solid #eee; vertical-align: top; }
  td.qty { text-align: right; white-space: nowrap; width: 110px; }
  tr { break-inside: avoid; }
  .section { break-inside: avoid; }
  .empty { color: #999; font-style: italic; padding: 4px 8px; }
  .footer { margin-top: 24px; color: #999; font-size: 10px; }
</style>
</head>
<body>
  <h1>Demo Sheet</h1>
  <p class="subtitle">Demolition scope &amp; quantities</p>

  <div class="header-grid">
    <div class="field"><div class="label">Insured</div><div class="value">{{or .InsuredName "—"}}</div></div>
    <div class="field"><div class="label">Property Address</div><div class="value">{{or .PropertyAddress "—"}}</div></div>
    <div class="field"><div class="label">Insurance Company</div><div class="value">{{or .InsuranceCompany "—"}}</div></div>
    <div class="field"><div class="label">Claim #</div><div class="value">{{or .ClaimNumber "—"}}</div></div>
    <div class="field"><div class="label">Policy #</div><div class="value">{{or .PolicyNumber "—"}}</div></div>
    <div class="field"><div class="label">Adjuster</div><div class="value">{{or .AdjusterName "—"}}{{if .AdjusterPhone}} · {{.AdjusterPhone}}{{end}}</div></div>
    <div class="field"><div class="label">Date of Loss</div><div class="value">{{or .DateOfLoss "—"}}</div></div>
    <div class="field"><div class="label">Date Started</div><div class="value">{{or .DateStarted "—"}}</div></div>
  </div>

  {{range .Rooms}}
  <div class="section">
    <h2>{{.Name}}</h2>
    {{if .Items}}
    <table>
      {{range .Items}}<tr><td>{{.Name}}</td><td class="qty">{{.Quantity}}</td></tr>{{end}}
    </table>
    {{else}}<div class="empty">No items recorded</div>{{end}}
  </div>
  {{end}}

  {{if .JobItems}}
  <div class="section">
    <h2>Job-Level Items</h2>
    <table>
      {{range .JobItems}}<tr><td>{{.Name}}</td><td class="qty">{{.Quantity}}</td></tr>{{end}}
    </table>
  </div>
  {{end}}

  <div class="footer">Generated {{.GeneratedAt}} · Reclaim</div>
</body>
</html>
`))

func buildPDFData(job *store.Job, items []*store.LineItem, generatedAt string) (*pdfData, error) {
	var rooms []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(job.Rooms, &rooms); err != nil {
		return nil, fmt.Errorf("unmarshal rooms: %w", err)
	}

	// item name -> quantities map, preserving the catalog order items were stored in
	type parsedItem struct {
		name       string
		quantities map[string]string
	}
	parsed := make([]parsedItem, 0, len(items))
	for _, it := range items {
		var q map[string]string
		if err := json.Unmarshal(it.Quantities, &q); err != nil {
			return nil, fmt.Errorf("unmarshal quantities for %q: %w", it.ItemName, err)
		}
		parsed = append(parsed, parsedItem{name: it.ItemName, quantities: q})
	}

	data := &pdfData{
		InsuredName:      joinNonEmpty(job.InsuredFirstName.String, job.InsuredLastName.String),
		PropertyAddress:  job.PropertyAddress.String,
		ClaimNumber:      job.ClaimNumber.String,
		PolicyNumber:     job.PolicyNumber.String,
		InsuranceCompany: job.InsuranceCompany.String,
		AdjusterName:     job.AdjusterName.String,
		AdjusterPhone:    job.AdjusterPhone.String,
		GeneratedAt:      generatedAt,
	}
	if job.DateOfLoss.Valid {
		data.DateOfLoss = job.DateOfLoss.Time.Format("Jan 2, 2006")
	}
	if job.DateStarted.Valid {
		data.DateStarted = job.DateStarted.Time.Format("Jan 2, 2006")
	}

	for _, room := range rooms {
		r := pdfRoom{Name: room.Name}
		for _, it := range parsed {
			if qty, ok := it.quantities[room.ID]; ok {
				r.Items = append(r.Items, pdfItem{Name: it.name, Quantity: qty})
			}
		}
		data.Rooms = append(data.Rooms, r)
	}
	for _, it := range parsed {
		if qty, ok := it.quantities[jobLevelKey]; ok {
			data.JobItems = append(data.JobItems, pdfItem{Name: it.name, Quantity: qty})
		}
	}
	return data, nil
}

func renderPDFHTML(job *store.Job, items []*store.LineItem, generatedAt string) (string, error) {
	data, err := buildPDFData(job, items, generatedAt)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := pdfTemplate.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute pdf template: %w", err)
	}
	return buf.String(), nil
}

func joinNonEmpty(a, b string) string {
	switch {
	case a != "" && b != "":
		return a + " " + b
	case a != "":
		return a
	default:
		return b
	}
}
