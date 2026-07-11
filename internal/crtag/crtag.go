package crtag

import "strings"

// Normalize はユーザー入力のタグを API 形式に整える。
// 例: "abc123" → "#ABC123", " #abc123 " → "#ABC123"
func Normalize(tag string) string {
	t := strings.ToUpper(strings.TrimSpace(tag))
	if t == "" {
		return t
	}
	if !strings.HasPrefix(t, "#") {
		t = "#" + t
	}
	return t
}
