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
	assert.Empty(t, UserIDFrom(ctx))
	assert.Empty(t, RequestIDFrom(ctx))
	assert.Empty(t, TraceIDFrom(ctx))
	assert.Empty(t, SpanIDFrom(ctx))
}

func TestNilValuesAreSafe(t *testing.T) {
	ctx := WithPropagatedValues(context.Background(), nil)
	assert.Empty(t, UserIDFrom(ctx))
	v, ok := PropagatedValuesFrom(ctx)
	assert.True(t, ok)
	assert.Nil(t, v)
}
