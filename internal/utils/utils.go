package utils

import (
	"log/slog"
	"strings"
)

func LoggerGoogleFormate(groups []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.LevelKey:
		a.Key = "severity"
		level, ok := a.Value.Any().(slog.Level)
		if !ok {
			return a
		}
		a.Value = getGCPLevelValue(level)
	case slog.MessageKey:
		a.Key = "message"
	}
	return a
}

func getGCPLevelValue(level slog.Level) slog.Value {
	var value slog.Value
	switch {
	case level >= slog.LevelError:
		value = slog.StringValue("ERROR")
	case level >= slog.LevelWarn:
		value = slog.StringValue("WARNING")
	case level >= slog.LevelInfo:
		value = slog.StringValue("INFO")
	default:
		value = slog.StringValue("DEBUG")
	}
	return value
}

func ParseSymbols(symbolsStr string) []string {
	parsedSymbols := []string{}
	segments := strings.Split(symbolsStr, ",")
	for _, seg := range segments {
		seg = strings.TrimSpace(seg)
		if len(seg) == 0 {
			continue
		}
		parsedSymbols = append(parsedSymbols, strings.ToUpper(seg))
	}
	return parsedSymbols
}

func SetFuncLogger(logger *slog.Logger, file string, funcName string) *slog.Logger {
	return logger.With("path", file+funcName)
}
