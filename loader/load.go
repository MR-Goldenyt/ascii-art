package loader

import (
	"fmt"
	"os"
	"strings"
)

const (
	asciiStart = 32  // ASCII printable characters start from space (' ')
	asciiEnd   = 126 // ASCII printable characters end at tilde ('~')
	charHeight = 8   // Each character is 8 lines tall
	charBlock  = 9   // Each character block in the banner file is 9 lines: 8 + 1 empty line
)

func LoadBanner(path string) (map[rune][]string, error) {
	// Read the entire banner file into memory
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read banner: %w", err)
	}

	// Normalize Windows-style line endings to Unix-style
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	// Split file content into lines
	lines := strings.Split(content, "\n")

	// Calculate expected number of lines in the banner file:
	// 95 characters (126 - 32 + 1) * 9 lines each + 1 leading empty line
	expectedLines := (asciiEnd-asciiStart+1)*charBlock + 1
	if len(lines) < expectedLines {
		return nil, fmt.Errorf("banner file is malformed: expected at least %d lines, got %d", expectedLines, len(lines))
	}

	// Initialize the map to hold ASCII art for each printable character
	bannerMap := make(map[rune][]string)

	// Loop through each printable ASCII character
	for i := asciiStart; i <= asciiEnd; i++ {
		// Calculate line indexes for this character’s 8 lines of ASCII art
		start := 1 + (i-asciiStart)*charBlock // Skip leading empty line
		end := start + charHeight             // Take 8 lines (not including the 9th blank line)

		// Ensure we don't go past the end of the file
		if end > len(lines) {
			return nil, fmt.Errorf("banner data incomplete for character '%c'", i)
		}

		// Store the 8 lines for this character in the map
		bannerMap[rune(i)] = lines[start:end]
	}

	// Return the completed banner map
	return bannerMap, nil
}
