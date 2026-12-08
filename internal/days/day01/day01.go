package day01

import (
	"errors"
	"fmt"

	"github.com/rzabcio/adventofcode-2026/internal/core"
)

const Part1Want int64 = 186276

func Part1(input []byte, logger *core.Logger) (int64, error) {
	containers, error := core.ParseInts(input)
	if error != nil {
		return 0, error
	}

	containerCounters := make(map[int64]int)
	for _, c := range containers {
		containerCounters[c]++
	}

	// find three most common containers
	result := int64(1)
	for range 3 {
		var mostCommon int64
		var mostCommonCount int
		for c, count := range containerCounters {
			if count > mostCommonCount {
				mostCommon = c
				mostCommonCount = count
			}
		}
		result *= mostCommon
		logger.Debug(fmt.Sprintf("Most common container: %d (%d times)", mostCommon, mostCommonCount))
		delete(containerCounters, mostCommon)
	}

	return result, nil
}

const Part2Want int64 = 0

func Part2(input []byte, logger *core.Logger) (int64, error) {
	return 0, errors.New("not implemented")
}
