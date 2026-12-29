package utils

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestGetErrorMessageFallbackLogsOriginalError(t *testing.T) {
	observedCore, logs := observer.New(zapcore.ErrorLevel)
	previousLogger := zap.L()
	zap.ReplaceGlobals(zap.New(observedCore))
	t.Cleanup(func() {
		zap.ReplaceGlobals(previousLogger)
	})

	message := GetErrorMessage(errors.New("database connection lost"))

	require.Equal(t, "error occurred", message)
	require.Equal(t, 1, logs.Len())
	require.Equal(t, "unhandled error", logs.All()[0].Message)
	require.Equal(t, "database connection lost", logs.All()[0].ContextMap()["error"])
}
