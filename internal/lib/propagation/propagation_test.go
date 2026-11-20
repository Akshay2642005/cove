package propagation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithPropagatedValuesRoundTrip(t *testing.T) {
	ctx := WithPropagatedValues(context.Background(), &PropagatedValues{UserID: "user_1", RequestID: "req_1"})
	assert.Equal(t, "user_1", UserIDFrom(ctx))
	assert.Equal(t, "req_1", RequestIDFrom(ctx))
}

func TestAccessorsReturnEmptyWhenMissing(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, "", UserIDFrom(ctx))
	assert.Equal(t, "", RequestIDFrom(ctx))
	assert.Equal(t, "", TraceIDFrom(ctx))
	assert.Equal(t, "", SpanIDFrom(ctx))
}

func TestNilValuesAreSafe(t *testing.T) {
	ctx := WithPropagatedValues(context.Background(), nil)
	assert.Equal(t, "", UserIDFrom(ctx))
	v, ok := PropagatedValuesFrom(ctx)
	assert.True(t, ok)
	assert.Nil(t, v)
}
