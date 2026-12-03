package main

import "testing"

func TestParseRunArgs(t *testing.T) {
	day, part, suffix, inputPath, debug, err := parseRunArgs([]string{
		"1", "2", "--debug", "--input", "test", "--input-path", "custom.txt",
	})
	if err != nil {
		t.Fatal(err)
	}
	if day != 1 || part != 2 || suffix != "test" || inputPath != "custom.txt" || !debug {
		t.Fatalf("parseRunArgs() = %d, %d, %q, %q, %t", day, part, suffix, inputPath, debug)
	}
}

func TestParseRunArgsDefaultsToFinalInput(t *testing.T) {
	_, _, suffix, _, debug, err := parseRunArgs([]string{"1", "1"})
	if err != nil {
		t.Fatal(err)
	}
	if suffix != "" || debug {
		t.Fatalf("parseRunArgs() defaults = suffix %q, debug %t", suffix, debug)
	}
}
