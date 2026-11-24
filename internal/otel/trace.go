package otel

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// TracerName is the instrumentation scope shared by Cove's spans.
const TracerName = "cove"

// TraceID returns the hex trace id of the active span, or an empty string when
// the context carries no valid span. Logs use it to correlate with traces.
func TraceID(ctx context.Context) string {
	spanContext := trace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return ""
	}
	return spanContext.TraceID().String()
}
