package model

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaginatedResponseJSONFields(t *testing.T) {
	resp := PaginatedResponse[int]{
		Data:       []int{1, 2},
		Page:       1,
		Limit:      2,
		Total:      2,
		TotalPages: 1,
	}
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	s := string(b)
	assert.Contains(t, s, "\"data\"")
	assert.Contains(t, s, "\"page\"")
	assert.Contains(t, s, "\"limit\"")
	assert.Contains(t, s, "\"total\"")
	assert.Contains(t, s, "\"totalPages\"")
}

func TestBaseEmbedsIdentifiersAndTimestamps(t *testing.T) {
	b := Base{
		BaseWithId:        BaseWithId{ID: uuid.New()},
		BaseWithCreatedAt: BaseWithCreatedAt{},
		BaseWithUpdatedAt: BaseWithUpdatedAt{},
	}
	assert.NotEqual(t, uuid.Nil, b.ID)
}
