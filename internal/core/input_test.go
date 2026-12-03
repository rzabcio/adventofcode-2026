package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateSuffix(t *testing.T) {
	tests := []struct {
		name    string
		suffix  string
		wantErr bool
	}{
		{name: "final input", suffix: ""},
		{name: "test input", suffix: "test"},
		{name: "numbered input", suffix: "test2"},
		{name: "hyphenated input", suffix: "example-2"},
		{name: "path traversal", suffix: "../secret", wantErr: true},
		{name: "spaces", suffix: "my test", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateSuffix(test.suffix); (err != nil) != test.wantErr {
				t.Fatalf("ValidateSuffix(%q) error = %v, wantErr %v", test.suffix, err, test.wantErr)
			}
		})
	}
}

func TestLoadInputFromOverridePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("first line\nsecond line\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := LoadInput(InputRequest{Day: 1, OverridePath: path})
	if err != nil {
		t.Fatal(err)
	}
	if got != "first line\nsecond line" {
		t.Fatalf("LoadInput() = %q, want trimmed input", got)
	}
}
