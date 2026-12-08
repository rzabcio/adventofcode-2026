package core

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type InputRequest struct {
	Day          int
	Suffix       string
	OverridePath string
}

func ValidateSuffix(suffix string) error {
	if suffix == "" {
		return nil
	}
	for _, char := range suffix {
		if (char < 'a' || char > 'z') &&
			(char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') &&
			char != '-' && char != '_' {
			return fmt.Errorf("invalid input suffix %q: use letters, numbers, '-' or '_'", suffix)
		}
	}
	return nil
}

func LoadInput(request InputRequest) ([]byte, error) {
	if request.Day < 1 {
		return nil, errors.New("day must be positive")
	}
	if request.OverridePath != "" {
		return read(request.OverridePath)
	}

	if err := ValidateSuffix(request.Suffix); err != nil {
		return nil, err
	}

	var filename string
	if request.Suffix == "" {
		filename = fmt.Sprintf("day%02d.txt", request.Day)
	} else {
		filename = fmt.Sprintf("day%02d.%s.txt", request.Day, request.Suffix)
	}
	return read(filepath.Join("data", filename))
}

func LoadInts(request InputRequest) ([]int64, error) {
	input, err := LoadInput(request)
	if err != nil {
		return nil, err
	}
	return ParseInts(input)
}

func ParseInts(input []byte) ([]int64, error) {
	fields := bytes.Fields(input)
	values := make([]int64, 0, len(fields))
	for index, field := range fields {
		value, err := strconv.ParseInt(string(field), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse integer %d %q: %w", index+1, field, err)
		}
		values = append(values, int64(value))
	}
	return values, nil
}

func ParseIntLines(input []byte) ([][]int64, error) {
	lines := strings.Split(string(input), "\n")
	values := make([][]int64, 0, len(lines))
	for lineNumber, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lineValues, err := ParseInts([]byte(line))
		if err != nil {
			return nil, fmt.Errorf("parse integer line %d: %w", lineNumber+1, err)
		}
		values = append(values, lineValues)
	}
	return values, nil
}

func read(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read input %q: %w", path, err)
	}
	return data, nil
}
