package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

func LoadInput(request InputRequest) (string, error) {
	if request.Day < 1 {
		return "", errors.New("day must be positive")
	}
	if request.OverridePath != "" {
		return read(request.OverridePath)
	}

	if err := ValidateSuffix(request.Suffix); err != nil {
		return "", err
	}

	var filename string
	if request.Suffix == "" {
		filename = fmt.Sprintf("day%02d.txt", request.Day)
	} else {
		filename = fmt.Sprintf("day%02d.%s.txt", request.Day, request.Suffix)
	}
	return read(filepath.Join("data", filename))
}

func read(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input %q: %w", path, err)
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}
