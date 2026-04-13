package sanitize

import (
	"html"
	"strings"
)

func trimWhiteSpace(s string) string {
	return strings.TrimSpace(s)
}

func escapeHtml(s string) string {
	return html.EscapeString(s)
}

func normalizeString(s string) string {
	words := strings.Fields(s)
	return strings.Join(words, " ")
}

func String(s string) string {
	return normalizeString(escapeHtml(trimWhiteSpace(s)))
}
