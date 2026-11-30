package errs

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnauthorizedError(t *testing.T) {
	err := NewUnauthorizedError("no token", false)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusUnauthorized, err.Status)
	assert.Equal(t, "no token", err.Detail)
}

func TestForbiddenError(t *testing.T) {
	err := NewForbiddenError("forbidden", false)
	assert.Equal(t, http.StatusForbidden, err.Status)
}

func TestNotFoundError(t *testing.T) {
	err := NewNotFoundError("missing", false, nil)
	assert.Equal(t, http.StatusNotFound, err.Status)
}

func TestConflictError(t *testing.T) {
	err := NewConflictError("conflict", false)
	assert.Equal(t, http.StatusConflict, err.Status)
}

func TestBadRequestErrorCarriesFields(t *testing.T) {
	fields := []FieldError{{Field: "type", Error: "is required"}}
	err := NewBadRequestError("bad", false, nil, fields, nil)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusBadRequest, err.Status)
	assert.Len(t, err.Errors, 1)
	assert.Equal(t, "type", err.Errors[0].Field)
}

func TestValidationError(t *testing.T) {
	err := ValidationError(assert.AnError)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusBadRequest, err.Status)
}

func TestHTTPErrorErrorReturnsDetail(t *testing.T) {
	err := NewBadRequestError("detail text", false, nil, nil, nil)
	assert.Equal(t, "detail text", err.Error())
}
