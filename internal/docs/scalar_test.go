package docs

import (
	"encoding/json"
	"testing"
)

func TestBuildMergedSpec(t *testing.T) {
	raw, err := buildMergedSpec()
	if err != nil {
		t.Fatalf("buildMergedSpec() error: %v", err)
	}

	var doc openAPIDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("failed to unmarshal merged spec: %v", err)
	}

	if doc.OpenAPI != "3.0.3" {
		t.Fatalf("expected openapi 3.0.3, got %q", doc.OpenAPI)
	}
	if len(doc.Tags) != 9 {
		t.Fatalf("expected 9 tags, got %d", len(doc.Tags))
	}
	if len(doc.Paths) == 0 {
		t.Fatal("expected merged paths to be non-empty")
	}
	if _, ok := doc.Paths["/health"]; !ok {
		t.Fatal("expected /health path in merged spec")
	}
	if _, ok := doc.Paths["/users/login"]; !ok {
		t.Fatal("expected /users/login path in merged spec")
	}
}
