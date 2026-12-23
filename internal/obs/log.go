package obs

import (
	"context"
	"errors"
	"log/slog"
)

// MultiHandler is a slog.Handler that filters records by level and sends them to every one of its
// handlers. it is a workaround until slog supports multiple handlers, see
// https://github.com/golang/go/issues/56345
type MultiHandler struct {
	level    slog.Level
	handlers []slog.Handler
}

func NewMultiHandler(level slog.Level, handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{level: level, handlers: handlers}
}

func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= m.level.Level()
}

func (m *MultiHandler) Handle(ctx context.Context, r slog.Record) error {
	if !m.Enabled(ctx, r.Level) {
		return nil
	}

	// every handler gets the record, so one that fails (an exporter that is down) does not
	// silence the others
	var errs []error
	for _, v := range m.handlers {
		if err := v.Handle(ctx, r.Clone()); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, 0, len(m.handlers))
	for _, v := range m.handlers {
		newHandlers = append(newHandlers, v.WithAttrs(attrs))
	}
	return &MultiHandler{level: m.level, handlers: newHandlers}
}

func (m *MultiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, 0, len(m.handlers))
	for _, v := range m.handlers {
		newHandlers = append(newHandlers, v.WithGroup(name))
	}
	return &MultiHandler{level: m.level, handlers: newHandlers}
}
