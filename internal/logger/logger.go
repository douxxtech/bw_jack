// Package logger provides a charmbracelet logger with some styling presets.
package logger

import (
	"os"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

// GetLogger returns a [log.Logger] pointer with some additional styling.
func GetLogger() *log.Logger {
	var logger *log.Logger = log.NewWithOptions(os.Stderr, log.Options{
		Level:           log.InfoLevel,
		ReportTimestamp: true,
		TimeFormat:      "[15:04:05]",
	})

	styles := log.DefaultStyles()
	styles.Levels[log.DebugLevel] = lipgloss.NewStyle().SetString("[DEBUG]")
	styles.Levels[log.InfoLevel] = lipgloss.NewStyle().SetString("[INFO]")
	styles.Levels[log.WarnLevel] = lipgloss.NewStyle().SetString("[WARN]")
	styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().SetString("[ERROR]")
	logger.SetStyles(styles)

	return logger
}
