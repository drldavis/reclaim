package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	jobReportMissingValue     = "—"
	jobReportFilenameMaxRunes = 80
	jobReportLargePhotoCount  = 10
	jobLevelKey               = "job"
)

// lineItemValue mirrors the mobile value stored under each room key in a line
// item's JSON data.
type lineItemValue struct {
	Count      string            `json:"count"`
	Booleans   map[string]bool   `json:"booleans"`
	Selections map[string]string `json:"selections"`
}

// jobReportStore provides the tenant-scoped reads needed to compose a Job
// Report snapshot. A caller that needs strict snapshot isolation can supply a
// store implementation backed by a single database transaction.
type jobReportStore interface {
	GetJob(context.Context, *store.GetJobParams) (*store.Job, error)
	ListRoomsByJob(context.Context, *store.ListRoomsByJobParams) ([]*store.ListRoomsByJobRow, error)
	ListLineItemsByJob(context.Context, *store.ListLineItemsByJobParams) ([]*store.LineItem, error)
	ListImagesForJobReport(context.Context, *store.ListImagesForJobReportParams) ([]*store.Image, error)
	CountRecentPendingImagesByJob(context.Context, *store.CountRecentPendingImagesByJobParams) (int64, error)
	ListDailyHumidityReadingsByJob(context.Context, *store.ListDailyHumidityReadingsByJobParams) ([]*store.DailyHumidityReading, error)
	GetTenant(context.Context, pgtype.UUID) (*store.Tenant, error)
}

// JobReportService composes the server-owned Job Report snapshot from the
// current job state. It intentionally does not render, store, or publish the
// PDF; those steps belong to report publication.
type JobReportService struct {
	store jobReportStore
	clock func() time.Time
}

// NewJobReportService creates a JobReportService.
func NewJobReportService(store jobReportStore, clock func() time.Time) *JobReportService {
	return &JobReportService{store: store, clock: clock}
}

// jobReportRoom is the report-owned representation of a relational Room.
type jobReportRoom struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// JobReportComposition is a request-start snapshot of everything needed to
// render the current Job Report PDF.
type JobReportComposition struct {
	JobID            string
	Filename         string
	TenantName       string
	GeneratedAt      time.Time
	GeneratedAtLocal string
	JobDetails       JobReportJobDetails
	DemoSheet        JobReportDemoSheet
	Photos           *JobReportPhotos
	HumidityReadings *JobReportHumidityReadings
}

// JobReportJobDetails captures the user-facing job fields shown in the report
// header.
type JobReportJobDetails struct {
	InsuredName      string
	InsuredPhone     string
	InsuredEmail     string
	PropertyAddress  string
	InsuranceCompany string
	PolicyNumber     string
	ClaimNumber      string
	AdjusterName     string
	AdjusterPhone    string
	DateOfLoss       string
	DateStarted      string
	Status           string
	WaterCategory    string
	RoomNames        string
}

// JobReportDemoSheet is the always-present demolition scope section.
type JobReportDemoSheet struct {
	IsEmpty       bool
	JobLevelItems []JobReportLineItem
	Rooms         []JobReportRoom
}

// JobReportRoom is one room within the Demo Sheet.
type JobReportRoom struct {
	Name    string
	IsEmpty bool
	Items   []JobReportLineItem
}

// JobReportLineItem is a named line item rendered in the Demo Sheet.
type JobReportLineItem struct {
	Name  string
	Value string
}

// JobReportPhotos is the optional embedded-photos section. It is omitted from
// the composition when the job has no completed photos.
type JobReportPhotos struct {
	Count       int
	LargeReport bool
	Groups      []JobReportPhotoGroup
}

// JobReportPhotoGroup collects photos for one room and one date.
type JobReportPhotoGroup struct {
	RoomName string
	Date     string
	Photos   []JobReportPhoto
}

// JobReportPhoto identifies one completed photo to embed in the report.
type JobReportPhoto struct {
	ObjectKey     string
	ContentType   string
	Sequence      int
	SnapshotBytes []byte
}

// JobReportHumidityReadings is the optional Daily Humidity Readings section.
// It is omitted when every stored entry is date-only (contains no numeric
// values in any reading group).
type JobReportHumidityReadings struct {
	Count   int
	Entries []JobReportHumidityEntry
}

// JobReportHumidityEntry is one dated row set in the humidity section.
type JobReportHumidityEntry struct {
	LoggedDate string
	Rows       []JobReportHumidityRow
}

// JobReportHumidityRow is one location's readings for a single date.
type JobReportHumidityRow struct {
	Location         string
	RelativeHumidity string
	Temperature      string
	GPP              string
}

// Compose reads the current job, line items, completed photos, humidity
// readings, and tenant branding from the store and builds a report snapshot.
// The timeZone must be a valid IANA location other than "Local".
func (s *JobReportService) Compose(ctx context.Context, jobID, tenantID, timeZone string) (*JobReportComposition, error) {
	jid, err := parseUUID(jobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid jobID", ErrNotFound)
	}
	tid, err := parseUUID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid tenantID", ErrNotFound)
	}
	loc, err := jobReportLoadLocation(timeZone)
	if err != nil {
		return nil, err
	}

	generatedAt := s.clock().UTC()
	job, err := s.store.GetJob(ctx, &store.GetJobParams{ID: jid, TenantID: tid})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job %s: %w", jobID, ErrNotFound)
		}
		return nil, fmt.Errorf("get job %s: %w", jobID, err)
	}
	rooms, err := s.store.ListRoomsByJob(ctx, &store.ListRoomsByJobParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list rooms for job %s: %w", jobID, err)
	}

	pendingCount, err := s.store.CountRecentPendingImagesByJob(ctx, &store.CountRecentPendingImagesByJobParams{
		JobID:     jid,
		TenantID:  tid,
		CreatedAt: pgtype.Timestamptz{Time: generatedAt.Add(-imageUploadPresignTTL), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("count pending images for job %s: %w", jobID, err)
	}
	if pendingCount > 0 {
		return nil, fmt.Errorf("waiting for %d photo uploads: %w", pendingCount, ErrConflict)
	}

	lineItems, err := s.store.ListLineItemsByJob(ctx, &store.ListLineItemsByJobParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list line items for job %s: %w", jobID, err)
	}

	images, err := s.store.ListImagesForJobReport(ctx, &store.ListImagesForJobReportParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list images for job %s: %w", jobID, err)
	}

	readings, err := s.store.ListDailyHumidityReadingsByJob(ctx, &store.ListDailyHumidityReadingsByJobParams{JobID: jid, TenantID: tid})
	if err != nil {
		return nil, fmt.Errorf("list humidity readings for job %s: %w", jobID, err)
	}

	tenant, err := s.store.GetTenant(ctx, tid)
	if err != nil {
		return nil, fmt.Errorf("get tenant %s: %w", tenantID, err)
	}

	composition, err := buildJobReportComposition(job, rooms, lineItems, images, readings, tenant, generatedAt, loc, jobID)
	if err != nil {
		return nil, fmt.Errorf("build job report composition for job %s: %w", jobID, err)
	}
	return composition, nil
}

func jobReportLoadLocation(timeZone string) (*time.Location, error) {
	if timeZone == "" || timeZone == "Local" {
		return nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid time_zone", ErrValidation)
	}
	return loc, nil
}

func buildJobReportComposition(
	job *store.Job,
	rooms []*store.ListRoomsByJobRow,
	lineItems []*store.LineItem,
	images []*store.Image,
	readings []*store.DailyHumidityReading,
	tenant *store.Tenant,
	generatedAt time.Time,
	loc *time.Location,
	rawJobID string,
) (*JobReportComposition, error) {
	roomSections := toReportRooms(rooms)
	jobDetails, err := buildJobReportJobDetails(job, roomSections)
	if err != nil {
		return nil, err
	}

	demoSheet, err := buildJobReportDemoSheet(roomSections, lineItems)
	if err != nil {
		return nil, err
	}

	photos, err := buildJobReportPhotos(images, roomSections, loc)
	if err != nil {
		return nil, err
	}
	humidityReadings, err := buildJobReportHumidityReadings(readings)
	if err != nil {
		return nil, err
	}

	composition := &JobReportComposition{
		JobID:            rawJobID,
		Filename:         BuildJobReportFilename(job, rawJobID),
		TenantName:       strings.TrimSpace(tenant.Name),
		GeneratedAt:      generatedAt,
		GeneratedAtLocal: generatedAt.In(loc).Format("Jan 2, 2006 3:04 PM MST"),
		JobDetails:       jobDetails,
		DemoSheet:        demoSheet,
	}
	if photos != nil {
		composition.Photos = photos
	}
	if humidityReadings != nil {
		composition.HumidityReadings = humidityReadings
	}
	return composition, nil
}

func toReportRooms(rooms []*store.ListRoomsByJobRow) []jobReportRoom {
	result := make([]jobReportRoom, 0, len(rooms))
	for _, room := range rooms {
		result = append(result, jobReportRoom{ID: room.ID.String(), Name: room.Name})
	}
	return result
}

func buildJobReportJobDetails(job *store.Job, rooms []jobReportRoom) (JobReportJobDetails, error) {
	return JobReportJobDetails{
		InsuredName:      jobReportInsuredName(job),
		InsuredPhone:     jobReportJobField(job.InsuredPhone),
		InsuredEmail:     jobReportJobField(job.InsuredEmail),
		PropertyAddress:  jobReportJobField(job.PropertyAddress),
		InsuranceCompany: jobReportJobField(job.InsuranceCompany),
		PolicyNumber:     jobReportJobField(job.PolicyNumber),
		ClaimNumber:      jobReportJobField(job.ClaimNumber),
		AdjusterName:     jobReportJobField(job.AdjusterName),
		AdjusterPhone:    jobReportJobField(job.AdjusterPhone),
		DateOfLoss:       jobReportDate(job.DateOfLoss),
		DateStarted:      jobReportDate(job.DateStarted),
		Status:           jobReportStatus(job.Status),
		WaterCategory:    jobReportWaterCategory(job),
		RoomNames:        jobReportRoomNames(rooms),
	}, nil
}

func buildJobReportDemoSheet(rooms []jobReportRoom, items []*store.LineItem) (JobReportDemoSheet, error) {
	type parsedItem struct {
		name   string
		values map[string]lineItemValue
	}
	parsed := make([]parsedItem, 0, len(items))
	for _, it := range items {
		var values map[string]lineItemValue
		if err := json.Unmarshal(it.ItemData, &values); err != nil {
			return JobReportDemoSheet{}, fmt.Errorf("decode item_data for %q: %w", it.ItemName, err)
		}
		parsed = append(parsed, parsedItem{name: it.ItemName, values: values})
	}

	demoSheet := JobReportDemoSheet{}

	for _, it := range parsed {
		if value, ok := it.values[jobLevelKey]; ok {
			demoSheet.JobLevelItems = append(demoSheet.JobLevelItems, JobReportLineItem{
				Name:  it.name,
				Value: formatItemValue(value),
			})
		}
	}

	for _, room := range rooms {
		roomSection := JobReportRoom{Name: room.Name}
		for _, it := range parsed {
			if value, ok := it.values[room.ID]; ok {
				roomSection.Items = append(roomSection.Items, JobReportLineItem{
					Name:  it.name,
					Value: formatItemValue(value),
				})
			}
		}
		roomSection.IsEmpty = len(roomSection.Items) == 0
		demoSheet.Rooms = append(demoSheet.Rooms, roomSection)
	}

	demoSheet.IsEmpty = len(demoSheet.JobLevelItems) == 0 && jobReportAllRoomsEmpty(demoSheet.Rooms)
	return demoSheet, nil
}

func formatItemValue(value lineItemValue) string {
	var parts []string
	if value.Count != "" {
		parts = append(parts, value.Count)
	}
	for _, group := range sortedKeys(value.Selections) {
		if choice := value.Selections[group]; choice != "" {
			parts = append(parts, choice)
		}
	}
	for _, name := range sortedKeys(value.Booleans) {
		if value.Booleans[name] {
			parts = append(parts, name)
		}
	}
	if len(parts) == 0 {
		return jobReportMissingValue
	}
	return strings.Join(parts, " · ")
}

func sortedKeys[Value any](values map[string]Value) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func jobReportAllRoomsEmpty(rooms []JobReportRoom) bool {
	for _, room := range rooms {
		if !room.IsEmpty {
			return false
		}
	}
	return true
}

func buildJobReportPhotos(images []*store.Image, rooms []jobReportRoom, loc *time.Location) (*JobReportPhotos, error) {
	if len(images) == 0 {
		return nil, nil
	}

	// Images are constrained to current rooms by the relational foreign key;
	// an unknown room indicates inconsistent data rather than an unassigned photo.
	knownRoomIDs := make(map[string]struct{}, len(rooms))
	for _, room := range rooms {
		knownRoomIDs[room.ID] = struct{}{}
	}

	imagesByRoomID := make(map[string][]*store.Image)
	for _, image := range images {
		roomID := image.RoomID.String()
		if _, known := knownRoomIDs[roomID]; !known {
			return nil, fmt.Errorf("image %s references unknown room %s", image.ID.String(), roomID)
		}
		imagesByRoomID[roomID] = append(imagesByRoomID[roomID], image)
	}

	groups := make([]JobReportPhotoGroup, 0)

	for _, room := range rooms {
		roomImages := imagesByRoomID[room.ID]
		if len(roomImages) == 0 {
			continue
		}
		groups = append(groups, jobReportPhotoGroupsForRoom(room.Name, roomImages, loc)...)
	}

	sequence := 1
	for groupIndex := range groups {
		for photoIndex := range groups[groupIndex].Photos {
			groups[groupIndex].Photos[photoIndex].Sequence = sequence
			sequence++
		}
	}

	return &JobReportPhotos{
		Count:       len(images),
		LargeReport: len(images) >= jobReportLargePhotoCount,
		Groups:      groups,
	}, nil
}

func jobReportPhotoGroupsForRoom(roomName string, images []*store.Image, loc *time.Location) []JobReportPhotoGroup {
	byDate := make(map[string][]*store.Image)
	for _, image := range images {
		dateKey := image.CreatedAt.Time.In(loc).Format("2006-01-02")
		byDate[dateKey] = append(byDate[dateKey], image)
	}

	dateKeys := sortedKeys(byDate)
	groups := make([]JobReportPhotoGroup, 0, len(dateKeys))
	for _, dateKey := range dateKeys {
		dayImages := byDate[dateKey]
		sort.Slice(dayImages, func(i, j int) bool {
			a, b := dayImages[i], dayImages[j]
			if !a.CreatedAt.Time.Equal(b.CreatedAt.Time) {
				return a.CreatedAt.Time.Before(b.CreatedAt.Time)
			}
			if a.ObjectKey != b.ObjectKey {
				return a.ObjectKey < b.ObjectKey
			}
			return uuid.UUID(a.ID.Bytes).String() < uuid.UUID(b.ID.Bytes).String()
		})
		photos := make([]JobReportPhoto, len(dayImages))
		for i, image := range dayImages {
			photos[i] = JobReportPhoto{
				ObjectKey:   image.ObjectKey,
				ContentType: image.ContentType,
			}
		}
		groups = append(groups, JobReportPhotoGroup{
			RoomName: roomName,
			Date:     jobReportFormatPhotoDate(dateKey),
			Photos:   photos,
		})
	}
	return groups
}

func jobReportFormatPhotoDate(dateKey string) string {
	t, err := time.Parse("2006-01-02", dateKey)
	if err != nil {
		return dateKey
	}
	return t.Format("January 2, 2006")
}

func buildJobReportHumidityReadings(stored []*store.DailyHumidityReading) (*JobReportHumidityReadings, error) {
	entries := make([]JobReportHumidityEntry, 0, len(stored))

	// Stored entries are returned newest-first; render oldest-first.
	for i := len(stored) - 1; i >= 0; i-- {
		storedEntry := stored[i]
		entry, err := dailyHumidityReadingFromStore(storedEntry)
		if err != nil {
			return nil, fmt.Errorf("decode humidity reading: %w", err)
		}
		if !jobReportHasNumericHumidityReadings(entry.Readings) {
			continue
		}
		entries = append(entries, JobReportHumidityEntry{
			LoggedDate: jobReportFormatHumidityDate(entry.LoggedDate),
			Rows:       jobReportHumidityRows(entry.Readings),
		})
	}

	if len(entries) == 0 {
		return nil, nil
	}
	return &JobReportHumidityReadings{Count: len(entries), Entries: entries}, nil
}

func jobReportHasNumericHumidityReadings(groups DailyHumidityReadingGroups) bool {
	for _, group := range []HumidityReadingValues{
		groups.AffectedArea,
		groups.UnaffectedArea,
		groups.Outdoors,
		groups.Dehumidifier1,
		groups.Dehumidifier2,
		groups.ACUnit,
	} {
		if group.RelativeHumidity != nil || group.Temperature != nil || group.GPP != nil {
			return true
		}
	}
	return false
}

func jobReportHumidityRows(groups DailyHumidityReadingGroups) []JobReportHumidityRow {
	return []JobReportHumidityRow{
		jobReportHumidityRow("Affected Area", groups.AffectedArea),
		jobReportHumidityRow("Unaffected Area", groups.UnaffectedArea),
		jobReportHumidityRow("Outdoors", groups.Outdoors),
		jobReportHumidityRow("Dehumidifier 1", groups.Dehumidifier1),
		jobReportHumidityRow("Dehumidifier 2", groups.Dehumidifier2),
		jobReportHumidityRow("AC Unit", groups.ACUnit),
	}
}

func jobReportHumidityRow(location string, values HumidityReadingValues) JobReportHumidityRow {
	return JobReportHumidityRow{
		Location:         location,
		RelativeHumidity: jobReportNumber(values.RelativeHumidity),
		Temperature:      jobReportNumber(values.Temperature),
		GPP:              jobReportNumber(values.GPP),
	}
}

func jobReportNumber(number *json.Number) string {
	if number == nil {
		return jobReportMissingValue
	}
	return number.String()
}

func jobReportFormatHumidityDate(value string) string {
	date, err := time.Parse(humidityReadingsDateLayout, value)
	if err != nil {
		return value
	}
	return date.Format("January 2, 2006")
}

// BuildJobReportFilename returns the server-authoritative filename for a Job
// Report. It uses "<First Last>-job-report.pdf" when the insured name is
// usable, falling back to "job-<short-id>-job-report.pdf" otherwise.
func BuildJobReportFilename(job *store.Job, jobID string) string {
	component := jobReportFilenameComponent(jobReportInsuredName(job))
	if component == "" {
		component = "job-" + jobReportFallbackID(job, jobID)
	}
	return component + "-job-report.pdf"
}

// jobReportFallbackID returns a short, filename-safe identifier for the job.
// It prefers the validated UUID stored on the job, then a prefix of the
// provided jobID, and finally the full provided ID for short/non-UUID values.
// It never panics on short or empty inputs.
func jobReportFallbackID(job *store.Job, jobID string) string {
	if job != nil && job.ID.Valid {
		id := uuid.UUID(job.ID.Bytes).String()
		if len(id) >= 8 {
			return id[:8]
		}
		return id
	}
	if len(jobID) >= 8 {
		return jobID[:8]
	}
	return jobID
}

func jobReportFilenameComponent(value string) string {
	component := make([]rune, 0, len(value))
	pendingSeparator := false
	for _, character := range strings.TrimSpace(value) {
		switch {
		case unicode.IsLetter(character) || unicode.IsDigit(character):
			if pendingSeparator && len(component) > 0 && len(component) < jobReportFilenameMaxRunes {
				component = append(component, '-')
			}
			pendingSeparator = false
			if len(component) < jobReportFilenameMaxRunes {
				component = append(component, character)
			}
		case unicode.IsSpace(character) || character == '-' || character == '_':
			pendingSeparator = len(component) > 0
		}
	}
	return strings.TrimRight(string(component), "-")
}

func jobReportInsuredName(job *store.Job) string {
	names := make([]string, 0, 2)
	if job.InsuredFirstName.Valid && strings.TrimSpace(job.InsuredFirstName.String) != "" {
		names = append(names, strings.TrimSpace(job.InsuredFirstName.String))
	}
	if job.InsuredLastName.Valid && strings.TrimSpace(job.InsuredLastName.String) != "" {
		names = append(names, strings.TrimSpace(job.InsuredLastName.String))
	}
	if len(names) == 0 {
		return jobReportMissingValue
	}
	return strings.Join(names, " ")
}

func jobReportJobField(value pgtype.Text) string {
	if !value.Valid {
		return jobReportMissingValue
	}
	trimmed := strings.TrimSpace(value.String)
	if trimmed == "" {
		return jobReportMissingValue
	}
	return trimmed
}

func jobReportDate(value pgtype.Date) string {
	if !value.Valid {
		return jobReportMissingValue
	}
	return value.Time.Format("January 2, 2006")
}

func jobReportRoomNames(rooms []jobReportRoom) string {
	names := make([]string, 0, len(rooms))
	for _, room := range rooms {
		names = append(names, room.Name)
	}
	if len(names) == 0 {
		return jobReportMissingValue
	}
	return strings.Join(names, ", ")
}

func jobReportStatus(status string) string {
	switch status {
	case "active":
		return "Active"
	case "completed":
		return "Completed"
	case "archived":
		return "Archived"
	default:
		return jobReportMissingValue
	}
}

func jobReportWaterCategory(job *store.Job) string {
	if !job.WaterCategory.Valid {
		return jobReportMissingValue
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
		return strings.TrimSpace(job.WaterCategory.String)
	}
}
