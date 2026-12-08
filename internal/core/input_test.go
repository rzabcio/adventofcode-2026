package core

import (
	"bytes"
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
	if !bytes.Equal(got, []byte("first line\nsecond line\n\n")) {
		t.Fatalf("LoadInput() = %q, want trimmed input", got)
	}
}

func TestLoadIntsFromOverridePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("57\n860\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := LoadInts(InputRequest{Day: 1, OverridePath: path})
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{57, 860}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("LoadInts() = %v, want %v", got, want)
	}
}

func TestParseIntsRejectsNonIntegerValues(t *testing.T) {
	if _, err := ParseInts([]byte("57\nnot-a-number\n")); err == nil {
		t.Fatal("ParseInts() error = nil, want parse error")
	}
}

func TestParseIntLines(t *testing.T) {
	got, err := ParseIntLines([]byte("1 2 3\n\n4 5 6\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := [][]int64{{1, 2, 3}, {4, 5, 6}}
	if len(got) != len(want) || len(got[0]) != len(want[0]) || len(got[1]) != len(want[1]) {
		t.Fatalf("ParseIntLines() = %v, want %v", got, want)
	}
	for row := range want {
		for column := range want[row] {
			if got[row][column] != want[row][column] {
				t.Fatalf("ParseIntLines() = %v, want %v", got, want)
			}
		}
	}
}
