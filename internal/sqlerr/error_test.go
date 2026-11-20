package sqlerr

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapCodeTable(t *testing.T) {
	cases := []struct {
		code string
		want Code
	}{
		{"23502", NotNullViolation},
		{"23503", ForeignKeyViolation},
		{"23505", UniqueViolation},
		{"23514", CheckViolation},
		{"23P01", ExcludeViolation},
		{"25P02", TransactionFailed},
		{"40P01", DeadlockDetected},
		{"53300", TooManyConnections},
		{"99999", Other},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, MapCode(c.code), c.code)
	}
}

func TestMapSeverityTable(t *testing.T) {
	assert.Equal(t, SeverityError, MapSeverity("ERROR"))
	assert.Equal(t, SeverityFatal, MapSeverity("FATAL"))
	assert.Equal(t, SeverityError, MapSeverity("UNKNOWN"))
}

func TestConvertPgError(t *testing.T) {
	src := &pgconn.PgError{
		Code:           "23505",
		Severity:       "ERROR",
		Message:        "duplicate key",
		TableName:      "events",
		ConstraintName: "idx_events_user_id_idempotency_key",
	}
	converted := ConvertPgError(src)
	require.NotNil(t, converted)
	assert.Equal(t, UniqueViolation, converted.Code)
	assert.Equal(t, "events", converted.TableName)
	assert.Equal(t, src, converted.Unwrap())
}

func TestErrCode(t *testing.T) {
	assert.Equal(t, Other, ErrCode(nil))
}
