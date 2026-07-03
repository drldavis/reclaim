package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/drldavis/reclaim/internal/store"
)

// jobLevelKey is the sentinel key in line_items.item_data for items not tied to a room.
const jobLevelKey = "job"

// lineItemValue mirrors the mobile app's LineItemValue shape stored per room key
// in the item_data JSONB: a count, named boolean flags, and pick-one selections.
// The API treats item_data as opaque, so this is the one server-side reader.
type lineItemValue struct {
	Count      string            `json:"count"`
	Booleans   map[string]bool   `json:"booleans"`
	Selections map[string]string `json:"selections"`
}

type pdfRoom struct {
	Name  string
	Items []pdfItem
}

type pdfItem struct {
	Name  string
	Value string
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
  td.val { text-align: right; white-space: nowrap; width: 200px; }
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
      {{range .Items}}<tr><td>{{.Name}}</td><td class="val">{{.Value}}</td></tr>{{end}}
    </table>
    {{else}}<div class="empty">No items recorded</div>{{end}}
  </div>
  {{end}}

  {{if .JobItems}}
  <div class="section">
    <h2>Job-Level Items</h2>
    <table>
      {{range .JobItems}}<tr><td>{{.Name}}</td><td class="val">{{.Value}}</td></tr>{{end}}
    </table>
  </div>
  {{end}}

  <div class="footer">Generated {{.GeneratedAt}} · Reclaim</div>
</body>
</html>
`))

// formatItemValue flattens a rich line-item value into one display string:
// count first, then selected choices, then checked flags — e.g. "24 · Carpet · After Hours".
// Units are not stored server-side (they live in the mobile catalog), so counts
// render bare unless the unit is embedded in the item name itself.
func formatItemValue(v lineItemValue) string {
	var parts []string
	if v.Count != "" {
		parts = append(parts, v.Count)
	}
	// Map iteration order is random; sort keys so regenerated PDFs are stable.
	for _, group := range sortedKeys(v.Selections) {
		if choice := v.Selections[group]; choice != "" {
			parts = append(parts, choice)
		}
	}
	for _, name := range sortedKeys(v.Booleans) {
		if v.Booleans[name] {
			parts = append(parts, name)
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " · ")
}

func buildPDFData(job *store.Job, items []*store.LineItem, generatedAt string) (*pdfData, error) {
	var rooms []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(job.Rooms, &rooms); err != nil {
		return nil, fmt.Errorf("unmarshal rooms: %w", err)
	}

	// item name -> per-room values, preserving the order items were stored in
	type parsedItem struct {
		name   string
		values map[string]lineItemValue
	}
	parsed := make([]parsedItem, 0, len(items))
	for _, it := range items {
		var v map[string]lineItemValue
		if err := json.Unmarshal(it.ItemData, &v); err != nil {
			return nil, fmt.Errorf("unmarshal item_data for %q: %w", it.ItemName, err)
		}
		parsed = append(parsed, parsedItem{name: it.ItemName, values: v})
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
			if v, ok := it.values[room.ID]; ok {
				r.Items = append(r.Items, pdfItem{Name: it.name, Value: formatItemValue(v)})
			}
		}
		data.Rooms = append(data.Rooms, r)
	}
	for _, it := range parsed {
		if v, ok := it.values[jobLevelKey]; ok {
			data.JobItems = append(data.JobItems, pdfItem{Name: it.name, Value: formatItemValue(v)})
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

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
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
