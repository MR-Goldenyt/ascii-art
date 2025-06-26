package printer

import (
	"fmt"
	"strings"
)

// RenderLine renders a single line of text as ASCII art using the bannerMap.
// It prints each row (slice) of all characters side by side to form a complete ASCII-art line.
func RenderLine(line string, bannerMap map[rune][]string) {
	const charHeight = 8 // Each character in the font is 8 lines tall

	// Loop through each row of the character height (from top to bottom)
	for row := 0; row < charHeight; row++ {
		// Iterate over each character in the input line
		for _, ch := range line {
			// If the character exists in the bannerMap, print its current row
			if charLines, ok := bannerMap[ch]; ok {
				fmt.Print(charLines[row])
			} else {
				// If the character isn't in the map (e.g., unsupported symbol),
				// print a blank space matching the width of a space character
				fmt.Print(strings.Repeat(" ", len(bannerMap[' '][row])))
			}
		}
		// Move to the next row after printing the current row of all characters
		fmt.Println()
	}
}

// PrintBanner prints the ASCII-art banner for the provided text using the bannerMap
func PrintBanner(text string, bannerMap map[rune][]string) {

	// lineBuffer accumulates characters for the current text line until a newline is hit
	var lineBuffer strings.Builder

	// containsText confirms if string contains any non-newline character
	containsText := false

	// newlineCount tracks how many consecutive newline characters we have seen
	newlineCount := 0

	// Iterate over each character in input string
	for _, ch := range text {
		if ch == '\n' {
			// When we hit a newline:
			// If lineBuffer has text, print its ASCII art, then reset it
			if lineBuffer.Len() > 0 {
				// RenderLine prints the ASCII art of a single line of text
				RenderLine(lineBuffer.String(), bannerMap)
				lineBuffer.Reset()
				newlineCount = 1 // reset to 1 because we just processed one newline after a line
			} else {
				newlineCount++
				// If this is the first newline and no previous line, print a blank line so '\n' alone produces output
				if newlineCount == 1 {
					fmt.Println()
				}
			}

		} else {
			// On any non-newline character:
			containsText = true
			// Reset newline count (since newlines broke)
			newlineCount = 0
			// Add character to lineBuffer for future ASCII art printing
			lineBuffer.WriteRune(ch)
		}
		// For the second (and more) consecutive newlines, print a blank line for each
		if newlineCount > 1 {
			fmt.Println() // print blank line only if multiple newlines in a row
		}
	}

	// After finishing iteration, if any leftover characters in lineBuffer, print them
	if lineBuffer.Len() > 0 {
		RenderLine(lineBuffer.String(), bannerMap)
		containsText = true
	}
	// Print newline for the trailing newline left after the loop
	if newlineCount >= 1 && containsText {
		fmt.Println()
	}
}
