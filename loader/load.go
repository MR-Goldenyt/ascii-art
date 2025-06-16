package loader

import (
	"fmt"
	"os"
	"strings"
)

const (
	asciiStart = 32
	asciiEnd   = 126
	charHeight = 8
	charBlock  = 9 // 8 lines per char + 1 empty line
)

func LoadBanner(path string) (map[rune][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read banner: %w", err)
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")

	// Adjusted for 1 leading blank line in the file
	expectedLines := (asciiEnd-asciiStart+1)*charBlock + 1
	if len(lines) < expectedLines {
		return nil, fmt.Errorf("banner file is malformed: expected at least %d lines, got %d", expectedLines, len(lines))
	}

	bannerMap := make(map[rune][]string)

	for i := asciiStart; i <= asciiEnd; i++ {
		start := 1 + (i-asciiStart)*charBlock // <--- fix: +1 shift
		end := start + charHeight

		if end > len(lines) {
			return nil, fmt.Errorf("banner data incomplete for character '%c'", i)
		}

		bannerMap[rune(i)] = lines[start:end]
	}

	return bannerMap, nil
}
