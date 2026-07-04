package service

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
)

// TestRenderPDFHTMLSmoke renders the template with rich item_data values and
// writes the HTML to a path given via PDF_SMOKE_OUT for manual inspection.
func TestRenderPDFHTMLSmoke(t *testing.T) {
	rooms := json.RawMessage(`[{"id":"r1","name":"Kitchen"},{"id":"r2","name":"Master Bath"}]`)
	job := &store.Job{
		InsuredFirstName: pgtype.Text{String: "Jane", Valid: true},
		InsuredLastName:  pgtype.Text{String: "Smith", Valid: true},
		PropertyAddress:  pgtype.Text{String: "123 Main St, Boise, ID", Valid: true},
		ClaimNumber:      pgtype.Text{String: "CLM-2026-0042", Valid: true},
		InsuranceCompany: pgtype.Text{String: "Acme Mutual", Valid: true},
		AdjusterName:     pgtype.Text{String: "Rob Ford", Valid: true},
		AdjusterPhone:    pgtype.Text{String: "(555) 010-2000", Valid: true},
		Rooms:            rooms,
	}
	items := []*store.LineItem{
		{ItemName: "Water Extraction", ItemData: json.RawMessage(`{"r1":{"count":"120","booleans":{"After Hours":true},"selections":{"Hard Surface/Carpet":"Carpet"}}}`)},
		{ItemName: "Tear Out Drywall - SF", ItemData: json.RawMessage(`{"r1":{"count":"48","booleans":{},"selections":{}},"r2":{"count":"24","booleans":{"After Hours":true},"selections":{}}}`)},
		{ItemName: "Dryer", ItemData: json.RawMessage(`{"r1":{"count":"1","booleans":{},"selections":{"Detach/Reset":"Detach","ELC/Gas":"Gas"}}}`)},
		{ItemName: "PPE - Suit Per Job #", ItemData: json.RawMessage(`{"job":{"count":"3","booleans":{},"selections":{}}}`)},
		{ItemName: "Haul Debris", ItemData: json.RawMessage(`{"job":{"count":"","booleans":{},"selections":{}}}`)},
	}

	html, err := renderPDFHTML(job, items, "Jul 3, 2026 1:00 PM MDT")
	if err != nil {
		t.Fatalf("renderPDFHTML: %v", err)
	}
	for _, want := range []string{
		"Jane Smith", "Kitchen", "Master Bath", "Job-Level Items",
		"120 · Carpet · After Hours", "1 · Detach · Gas", "—",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	if out := os.Getenv("PDF_SMOKE_OUT"); out != "" {
		if err := os.WriteFile(out, []byte(html), 0o644); err != nil {
			t.Fatalf("write smoke output: %v", err)
		}
	}
}
