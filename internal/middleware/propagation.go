package middleware

import (
	"context"

	"backend/internal/lib/propagation"
)

// Re-export contextutil types for backward compatibility.
// New code should import contextutil directly.

type PropagatedValues = propagation.PropagatedValues

func WithPropagatedValues(ctx context.Context, v *propagation.PropagatedValues) context.Context {
	return propagation.WithPropagatedValues(ctx, v)
}

func PropagatedValuesFrom(ctx context.Context) (*propagation.PropagatedValues, bool) {
	return propagation.PropagatedValuesFrom(ctx)
}

func RequestIDFrom(ctx context.Context) string {
	return propagation.RequestIDFrom(ctx)
}

func UserIDFrom(ctx context.Context) string {
	return propagation.UserIDFrom(ctx)
}

func TraceIDFrom(ctx context.Context) string {
	return propagation.TraceIDFrom(ctx)
}

func SpanIDFrom(ctx context.Context) string {
	return propagation.SpanIDFrom(ctx)
}

// Ensure the type alias works correctly at compile time.
var _ PropagatedValues = propagation.PropagatedValues{}
