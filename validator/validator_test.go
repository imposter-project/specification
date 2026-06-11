package validator

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func decode(t *testing.T, src string) interface{} {
	t.Helper()
	var doc interface{}
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatalf("failed to decode YAML: %v", err)
	}
	return doc
}

func TestNew(t *testing.T) {
	if _, err := New(); err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
}

func TestValidateValue(t *testing.T) {
	v, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	tests := []struct {
		name      string
		config    string
		wantValid bool
	}{
		{
			name: "current rest config",
			config: `
plugin: rest
resources:
  - path: /example
    method: GET
    response:
      content: "Hello world"
`,
			wantValid: true,
		},
		{
			name: "scripted response",
			config: `
plugin: rest
resources:
  - path: /users
    method: GET
    response:
      scriptFile: example.js
`,
			wantValid: true,
		},
		{
			name: "wiremock plugin",
			config: `
plugin: wiremock
`,
			wantValid: true,
		},
		{
			name: "legacy single response",
			config: `
plugin: rest
response:
  staticFile: data.json
`,
			wantValid: true,
		},
		{
			name: "unknown plugin is rejected",
			config: `
plugin: nonsense
`,
			wantValid: false,
		},
		{
			name: "unknown top-level field is rejected",
			config: `
plugin: rest
statikData: oops
`,
			wantValid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := v.ValidateValue(decode(t, tc.config))
			if result.Valid != tc.wantValid {
				t.Errorf("ValidateValue() valid = %v, want %v (errors: %v)",
					result.Valid, tc.wantValid, result.Errors)
			}
		})
	}
}

func TestValidateFileMultiDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "multi-config.yaml")
	contents := `
plugin: rest
resources:
  - path: /a
    method: GET
    response:
      content: "a"
---
plugin: rest
resources:
  - path: /b
    method: GET
    response:
      content: "b"
`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	v, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	results, err := v.ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile() returned error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 documents, got %d", len(results))
	}
	for _, r := range results {
		if !r.Valid {
			t.Errorf("expected document %s to be valid, errors: %v", r.Source, r.Errors)
		}
	}
}

func TestIsConfigFile(t *testing.T) {
	cases := map[string]bool{
		"imposter-config.yaml": true,
		"foo-config.yml":       true,
		"config.yaml":          false,
		"imposter-config.json": false,
	}
	for name, want := range cases {
		if got := IsConfigFile(name); got != want {
			t.Errorf("IsConfigFile(%q) = %v, want %v", name, got, want)
		}
	}
}
