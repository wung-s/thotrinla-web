package obs_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

// failingHandler accepts every record and fails to write it, like an exporter that is down
type failingHandler struct{ slog.Handler }

func (failingHandler) Enabled(context.Context, slog.Level) bool { return true }

func (failingHandler) Handle(context.Context, slog.Record) error { return errors.New("exporter down") }

func TestMultiHandler_Handle(t *testing.T) {
	t.Parallel()

	t.Run("a failing handler does not stop the others", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)

		var out bytes.Buffer
		logger := slog.New(obs.NewMultiHandler(slog.LevelInfo, failingHandler{}, slog.NewTextHandler(&out, nil)))

		logger.Info("still written")

		g.Expect(out.String()).To(ContainSubstring("still written"))
	})

	t.Run("records below the level are dropped", func(t *testing.T) {
		t.Parallel()
		g := NewWithT(t)

		var out bytes.Buffer
		logger := slog.New(obs.NewMultiHandler(slog.LevelInfo, slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})))

		logger.Debug("dropped")

		g.Expect(out.String()).To(BeEmpty())
	})
}
