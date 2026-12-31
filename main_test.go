package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRuleRedirect(t *testing.T) {
	t.Chdir(t.TempDir())
	if got := loadRules(false); len(got) != 0 {
		t.Fatalf("unexpected rules: %v", got)
	}
	rules := loadRules(true)
	if len(rules) != 1 || rules[0].From != "/ping" || rules[0].To != "https://github.com/soulteary/mini-shortener" {
		t.Fatalf("invalid example rule: %v", rules)
	}
	if err := os.WriteFile(RULES_FILE, []byte("invalid\n\"/docs\" => \"https://example.org/docs\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	previous := links
	t.Cleanup(func() { links = previous })
	links = make(map[string]string)
	for _, rule := range loadRules(false) {
		links[rule.From] = rule.To
	}
	for _, tc := range []struct {
		path     string
		code     int
		location string
	}{
		{"/docs?view=full", http.StatusTemporaryRedirect, "https://example.org/docs"},
		{"/missing", http.StatusOK, ""},
	} {
		rr := httptest.NewRecorder()
		route(rr, httptest.NewRequest("GET", tc.path, nil))
		if rr.Code != tc.code || rr.Header().Get("Location") != tc.location {
			t.Errorf("%s: %d %q", tc.path, rr.Code, rr.Header().Get("Location"))
		}
	}
}
