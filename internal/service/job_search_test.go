package service

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/drldavis/reclaim/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const searchTenantID = "10000000-0000-0000-0000-000000000001"

type searchFakeStore struct {
	listArgs *store.ListJobsByTenantParams
}

func (f *searchFakeStore) ListJobsByTenant(_ context.Context, args *store.ListJobsByTenantParams) ([]*store.Job, error) {
	f.listArgs = args
	return []*store.Job{}, nil
}

func (*searchFakeStore) InsertJob(context.Context, *store.InsertJobParams) (*store.Job, error) {
	panic("unexpected InsertJob")
}

func (*searchFakeStore) GetJob(context.Context, *store.GetJobParams) (*store.Job, error) {
	panic("unexpected GetJob")
}

func (*searchFakeStore) UpdateJobStatus(context.Context, *store.UpdateJobStatusParams) (*store.Job, error) {
	panic("unexpected UpdateJobStatus")
}

func (*searchFakeStore) UpdateJobFields(context.Context, *store.UpdateJobFieldsParams) (*store.Job, error) {
	panic("unexpected UpdateJobFields")
}

func (*searchFakeStore) UpdateJobWaterCategory(context.Context, *store.UpdateJobWaterCategoryParams) (pgtype.Text, error) {
	panic("unexpected UpdateJobWaterCategory")
}

func (*searchFakeStore) AppendRoom(context.Context, *store.AppendRoomParams) (*store.Job, error) {
	panic("unexpected AppendRoom")
}

func (*searchFakeStore) RemoveRoom(context.Context, *store.RemoveRoomParams) (*store.Job, error) {
	panic("unexpected RemoveRoom")
}

func (*searchFakeStore) DeleteJob(context.Context, *store.DeleteJobParams) (pgtype.Text, error) {
	panic("unexpected DeleteJob")
}

func (*searchFakeStore) DeleteImagesByRoom(context.Context, *store.DeleteImagesByRoomParams) ([]string, error) {
	panic("unexpected DeleteImagesByRoom")
}

func listSearchPatterns(t *testing.T, raw string) []string {
	t.Helper()
	fakeStore := &searchFakeStore{}
	svc := NewJobService(fakeStore, nil)

	_, err := svc.ListJobs(context.Background(), searchTenantID, raw, 20, 0)
	require.NoError(t, err)
	require.NotNil(t, fakeStore.listArgs)
	return fakeStore.listArgs.SearchPatterns
}

func TestListJobsBuildsSearchPatterns(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		expected []string
	}{
		{name: "empty", raw: "", expected: nil},
		{name: "whitespace only", raw: "   ", expected: nil},
		{name: "single token", raw: "smith", expected: []string{"%smith%"}},
		{name: "irregular spacing", raw: "  smith   maple  ", expected: []string{"%smith%", "%maple%"}},
		{name: "literal percent", raw: "50%", expected: []string{`%50\%%`}},
		{name: "literal underscore", raw: "a_b", expected: []string{`%a\_b%`}},
		{name: "literal backslash", raw: `back\slash`, expected: []string{`%back\\slash%`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, listSearchPatterns(t, tt.raw))
		})
	}
}

func TestListJobsCapsSearchCost(t *testing.T) {
	t.Run("truncates by rune", func(t *testing.T) {
		raw := strings.Repeat("é", maxSearchLength+1)
		patterns := listSearchPatterns(t, raw)

		require.Equal(t, []string{"%" + strings.Repeat("é", maxSearchLength) + "%"}, patterns)
		assert.True(t, utf8.ValidString(patterns[0]))
	})

	t.Run("limits tokens", func(t *testing.T) {
		patterns := listSearchPatterns(t, "one two three four five six seven eight nine ten eleven twelve")

		assert.Equal(t, []string{
			"%one%", "%two%", "%three%", "%four%", "%five%",
			"%six%", "%seven%", "%eight%", "%nine%", "%ten%",
		}, patterns)
	})
}
