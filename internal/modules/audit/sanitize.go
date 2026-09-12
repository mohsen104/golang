package audit

import (
	"encoding/json"
	"strings"
)

var sensitiveKeys = map[string]struct{}{
	"password":         {},
	"current_password": {},
	"new_password":     {},
	"token":            {},
	"refresh_token":    {},
	"access_token":     {},
	"secret":           {},
	"authorization":    {},
	"credential":       {},
	"credentials":      {},
	"password_hash":    {},
}

// SanitizeMetadata removes sensitive keys recursively and returns JSON bytes.
func SanitizeMetadata(meta map[string]any) (json.RawMessage, error) {
	if meta == nil {
		return json.RawMessage("{}"), nil
	}
	cleaned := sanitizeValue(meta)
	m, ok := cleaned.(map[string]any)
	if !ok || len(m) == 0 {
		return json.RawMessage("{}"), nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func sanitizeValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				continue
			}
			out[k] = sanitizeValue(val)
		}
		return out
	case []any:
		out := make([]any, 0, len(t))
		for _, item := range t {
			out = append(out, sanitizeValue(item))
		}
		return out
	default:
		return t
	}
}

func isSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	_, ok := sensitiveKeys[normalized]
	return ok
}
