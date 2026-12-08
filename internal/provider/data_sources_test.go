package provider

import (
	"strings"
	"testing"
)

func TestFindByName(t *testing.T) {
	name := func(s string) string { return s }

	got, err := findByName("collection", "infra/prod", []string{"Infra", "Infra/Prod"}, name)
	if err != nil || got != "Infra/Prod" {
		t.Errorf("case-insensitive match: got %q, %v", got, err)
	}
	if _, err := findByName("collection", "nope", []string{"Infra"}, name); err == nil || !strings.Contains(err.Error(), `Available: "Infra"`) {
		t.Errorf("missing: want list of available names, got %v", err)
	}
	if _, err := findByName("collection", "a", []string{"A", "a"}, name); err == nil || !strings.Contains(err.Error(), "2 collections") {
		t.Errorf("ambiguous: want error, got %v", err)
	}
	if _, err := findByName("organization", "x", nil, name); err == nil || !strings.Contains(err.Error(), "none are available") {
		t.Errorf("empty: want error, got %v", err)
	}
}
