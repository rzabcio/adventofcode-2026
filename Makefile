.PHONY: next-day fmt test lint-check check clean

GO_FILES := $(shell find . -name '*.go' -not -path './.git/*')
GO_TEST_PACKAGES := . ./internal/core ./internal/days

next-day:
	@last=$$(find internal/days -mindepth 1 -maxdepth 1 -type d -name 'day[0-9][0-9]' -printf '%f\n' | sed 's/day//' | sort -n | tail -1); \
	last=$$(printf '%s' "$$last" | sed 's/^0*//'); \
	last=$${last:-0}; \
	next=$$((last + 1)); \
	day=$$(printf '%02d' $$next); \
	dir="internal/days/day$$day"; \
	if [ -e "$$dir" ]; then echo "$$dir already exists"; exit 1; fi; \
	mkdir -p "$$dir"; \
	printf '%s\n' \
		'// Package day'"$$day"' solves Advent of Code 2026 Day '"$$day"'.' \
		'package day'"$$day" \
		'' \
		'import "github.com/rzabcio/adventofcode-2026/internal/core"' \
		'import "errors"' \
		'' \
		'const (' \
		'	Part1Want int64 = 0 // TODO: replace with the expected final answer' \
		'	Part2Want int64 = 0 // TODO: replace with the expected final answer' \
		')' \
		'' \
		'func Part1(input string, logger *core.Logger) (int64, error) {' \
		'	return 0, errors.New("not implemented")' \
		'}' \
		'' \
		'func Part2(input string, logger *core.Logger) (int64, error) {' \
		'	return 0, errors.New("not implemented")' \
		'}' > "$$dir/day$$day.go"; \
	sed -i '/^import (/a\\	"github.com/rzabcio/adventofcode-2026/internal/days/day'"$$day"'"' internal/days/registry.go; \
	sed -i '/puzzles := \[\]core.Puzzle{/a\\		{Day: '"$$next"', Part: 1, Name: "Day '"$$day"' / Part 1", Solve: day'"$$day"'.Part1, Expected: day'"$$day"'.Part1Want, HasExpected: true},\n		{Day: '"$$next"', Part: 2, Name: "Day '"$$day"' / Part 2", Solve: day'"$$day"'.Part2, Expected: day'"$$day"'.Part2Want, HasExpected: true},' internal/days/registry.go; \
	printf '# Add the test input for Day %s here.\n' "$$day" > "data/day$$day.test.txt"; \
	printf '# Add your final input for Day %s here.\n' "$$day" > "data/day$$day.txt"; \
	gofmt -w "$$dir/day$$day.go" internal/days/registry.go; \
	echo "Created day $$day"

fmt:
	gofmt -w $(GO_FILES)

test:
	go test $(GO_TEST_PACKAGES)

lint-check:
	@test -z "$$(gofmt -l $(GO_FILES))" || { echo "Go files are not formatted:"; gofmt -l $(GO_FILES); exit 1; }
	go vet $(GO_TEST_PACKAGES)

check: lint-check test

clean:
	rm -f logs/*.log logs/*.log.*
