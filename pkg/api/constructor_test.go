package api

import (
	"regexp"
	"testing"
)

func TestUserAgentFormat(t *testing.T) {
	t.Setenv("APP_VERSION", "1.2.3")
	got := NewCronitorApi("key", true).UserAgent
	if !regexp.MustCompile(`^monitorio-kubernetes/1\.2\.3 \(go/[^;]+; [a-z]+/[A-Za-z0-9_]+\)$`).MatchString(got) {
		t.Fatalf("unexpected User-Agent %q", got)
	}
}
