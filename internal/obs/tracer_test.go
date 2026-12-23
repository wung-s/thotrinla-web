package obs

import (
	"context"
	"sync"
	"testing"

	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
)

// records the spans it is handed so a test can see what reached the exporter
type recordingExporter struct {
	mu    sync.Mutex
	names []string
}

func (r *recordingExporter) ExportSpans(_ context.Context, spans []trace.ReadOnlySpan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range spans {
		r.names = append(r.names, v.Name())
	}
	return nil
}

func (r *recordingExporter) Shutdown(context.Context) error {
	return nil
}

func (r *recordingExporter) exported() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.names...)
}

func Test_setupTracer(t *testing.T) {
	t.Parallel()

	t.Run("shutdown flushes buffered spans to the exporter", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)
		ctx := context.Background()
		exporter := &recordingExporter{}

		shutdownFn, err := setupTracer(exporter, "obs-test")
		g.Expect(err).NotTo(HaveOccurred())

		_, span := otel.Tracer("obs-test").Start(ctx, "buffered-span")
		span.End()

		g.Expect(shutdownFn(ctx)).To(Succeed())
		g.Expect(exporter.exported()).To(ConsistOf("buffered-span"))
	})
}
