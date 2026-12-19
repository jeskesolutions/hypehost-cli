package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const logFilename = "hypehost-cli.log"

type debugLoggerKey struct{}

// The HTTP request can finish on a Bubble Tea worker. Keep diagnostics
// buffered until the terminal renderer has returned.
type terminalLog struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (l *terminalLog) Write(data []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.text.Write(data)
}

func (l *terminalLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return strings.TrimSpace(l.text.String())
}

func logEncoderConfig() zapcore.EncoderConfig {
	encoding := zap.NewProductionEncoderConfig()
	encoding.EncodeTime = zapcore.ISO8601TimeEncoder
	encoding.EncodeDuration = zapcore.StringDurationEncoder

	return encoding
}

func openLog(path string) (*zap.Logger, func(), error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)

	if err != nil {
		return nil, nil, err
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(logEncoderConfig()),
		zapcore.Lock(zapcore.AddSync(file)),
		zap.DebugLevel,
	)
	logger := zap.New(core, zap.ErrorOutput(zapcore.AddSync(io.Discard)))

	return logger, func() {
		_ = logger.Sync()
		_ = file.Close()
	}, nil
}

func executeWithLogs(root *cobra.Command, configPath string, save bool, messages i18n.Messages) error {
	var fileLogger *zap.Logger
	var closeFile func()
	var fileErr error
	var terminal terminalLog
	fileLog := func() *zap.Logger {
		if fileLogger == nil && fileErr == nil {
			path := filepath.Join(filepath.Dir(configPath), logFilename)
			fileLogger, closeFile, fileErr = openLog(path)
		}

		return fileLogger
	}
	defer func() {
		if closeFile != nil {
			closeFile()
		}
	}()

	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		debug, _ := cmd.Flags().GetBool("debug")

		if !debug {
			return
		}

		var logger *zap.Logger

		if save {
			logger = fileLog()
		}

		if logger == nil {
			encoding := logEncoderConfig()
			encoding.TimeKey = ""
			logger = zap.New(zapcore.NewCore(
				zapcore.NewConsoleEncoder(encoding),
				zapcore.AddSync(&terminal),
				zap.DebugLevel,
			))
		}

		cmd.SetContext(context.WithValue(cmd.Context(), debugLoggerKey{}, logger))
	}

	started := time.Now()
	cmd, err := root.ExecuteC()

	if cmd == nil {
		cmd = root
	}

	if err == nil && cmd.Flags().Changed("log-to-file") {
		save, _ = cmd.Flags().GetBool("log-to-file")
	}

	if save {
		if logger := fileLog(); logger != nil {
			logCommandResult(logger, cmd.CommandPath(), time.Since(started), err)
		}
	}

	if fileErr != nil {
		_ = showNotice(context.Background(), cmd.ErrOrStderr(), messages, warning, messages.LogFileFailed)
	}

	if diagnostics := terminal.String(); diagnostics != "" {
		_ = showNotice(context.Background(), cmd.ErrOrStderr(), messages, debugColor, diagnostics)
	}

	return reportCommandError(cmd, configPath, messages, err)
}

func logCommandResult(logger *zap.Logger, command string, duration time.Duration, err error) {
	fields := []zap.Field{zap.String("command", command), zap.Duration("duration", duration)}

	if err == nil {
		logger.Info("command completed", fields...)

		return
	}

	// Error messages and causes can contain arguments, URLs or credentials.
	// Record the typed category instead of the error text.
	var failure *hypeerrors.Error
	var kind hypeerrors.Kind

	switch {
	case errors.As(err, &failure):
		kind = failure.Kind
	case errors.As(err, &kind):
	default:
		kind = "command failed"
	}

	logger.Error("command failed", append(fields, zap.String("kind", string(kind)))...)
}
