package printer

import (
	"fmt"
	"strings"
)

// PrintBanner prints the ASCII-art banner for the provided text using the bannerMap
func PrintBanner(text string, bannerMap map[rune][]string) {
	const charHeight = 8

	// lineBuffer accumulates characters for the current text line until a newline is hit
	var lineBuffer strings.Builder

	// newlineCount tracks how many consecutive newline characters we have seen
	newlineCount := 0

	// Prints the newline that was leftout
	if len(text) > 0 && text[0] == '\n' {
		fmt.Println()
	}

	// printLine prints the ASCII art of a single line of text
	printLine := func(line string) {
		for row := 0; row < charHeight; row++ {
			for _, ch := range line {
				if charLines, ok := bannerMap[ch]; ok {
					fmt.Print(charLines[row]) // print ASCII art for this char's row
				} else {
					// print spaces for unknown characters (same width as space)
					fmt.Print(strings.Repeat(" ", len(bannerMap[' '][row])))
				}
			}
			fmt.Println() // move to next ASCII art line (row)
		}
	}

	// Iterate over each character in input string
	for _, ch := range text {
		if ch == '\n' {
			// When we hit a newline:
			// If lineBuffer has text, print its ASCII art, then reset it
			if lineBuffer.Len() > 0 {
				printLine(lineBuffer.String())
				lineBuffer.Reset()
			}

			newlineCount++ // increment count of consecutive newlines

			// For the second (and more) consecutive newlines, print a blank line for each
			if newlineCount > 1 {
				fmt.Println()
			}
		} else {
			// On any non-newline character:
			// Reset newline count (since newlines broke)
			newlineCount = 0
			// Add character to lineBuffer for future ASCII art printing
			lineBuffer.WriteRune(ch)
		}
	}

	// After finishing iteration, if any leftover characters in lineBuffer, print them
	if lineBuffer.Len() > 0 {
		printLine(lineBuffer.String())
	}

	// Prints the newline that was leftout
	if len(text) > 1 && text[len(text)-1] == '\n' {
		fmt.Println()
	}
}
