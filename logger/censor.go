package logger

import (
	"log/slog"
	"maps"
)

var censors = map[string]string{}

// AddCensor adds a key-value pair to censor sensitive information in logs
// key: the log attribute key to censor (e.g., "password", "api_key")
// maskedValue: the value to display instead (e.g., "***REDACTED***")
func AddCensor(key, maskedValue string) {
	censors[key] = maskedValue
}

// LoadCensorsFromMap loads multiple censors from a map[string]string
// This is useful when loading censor configuration from JSON or other config files
func LoadCensorsFromMap(censorMap map[string]string) {
	maps.Copy(censors, censorMap)
}

// CensorReplacer replace or mask log value in case of sensitive information
func CensorReplacer(groups []string, a slog.Attr) (slog.Attr, bool) {
	for k, v := range censors {
		if a.Key == k {
			return slog.String(k, v), true
		}
	}
	return a, false
}
