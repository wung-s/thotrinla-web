package main

import (
	"log/slog"
	"testing"

	. "github.com/onsi/gomega"
)

func Test_parseLogLevel(t *testing.T) {
	t.Parallel()

	testTable := map[string]slog.Level{
		"debug":   slog.LevelDebug,
		"info":    slog.LevelInfo,
		"warn":    slog.LevelWarn,
		"error":   slog.LevelError,
		"":        slog.LevelInfo,
		"verbose": slog.LevelInfo,
	}

	for input, want := range testTable {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			NewWithT(t).Expect(parseLogLevel(input)).To(Equal(want))
		})
	}
}
