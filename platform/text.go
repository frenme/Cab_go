package platform

import "strings"

func PlainText(text string) bool {
	for _, r := range text {
		if r == ' ' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

func Line(raw string, min, max int, msg string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) < min || len(text) > max || !PlainText(text) {
		return "", Bad(msg)
	}
	return text, nil
}
