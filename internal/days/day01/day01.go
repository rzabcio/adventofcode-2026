package day01

import (
	"github.com/rzabcio/adventofcode-2026/internal/core"
)

const Part1Want int64 = 186276

func Part1(input []byte) (int64, error) {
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
		delete(containerCounters, mostCommon)
	}

	return result, nil
}

const Part2Want int64 = 0

func Part2(input []byte) (int64, error) {
	containers, error := core.ParseInts(input)
	if error != nil {
		return 0, error
	}

	containerCounters := make(map[int64]int)
	for _, c := range containers {
		containerCounters[c]++
	}

	// find three lowest common containers
	result := int64(1)
	for range 3 {
		var lowestCommon int64
		lowestCommonCount := int(^uint(0) >> 1) // max int
		for c, count := range containerCounters {
			if count < lowestCommonCount {
				lowestCommon = c
				lowestCommonCount = count
			}
		}
		result *= lowestCommon
		delete(containerCounters, lowestCommon)
	}
	return result, nil
}
