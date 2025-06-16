package printer

import (
	"fmt"
	"strings"
)

const charHeight = 8 // The height of each character's ASCII representation

// PrintBanner prints the ASCII-art banner for the provided text using the bannerMap
func PrintBanner(text string, bannerMap map[rune][]string) {
	// Split input text by actual newline characters
	lines := []string{}
	start := 0
	for k, char := range text {
		if char == '\n' {
			if start != k {
				lines = append(lines, text[start:k])
			}
			lines = append(lines, "\n")
			start = k + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}

	// lines = strings.Split(text, "\n")
	// fmt.Printf("line:%#v\n", lines) //

	for _, line := range lines {
		if line == "\n" {
			fmt.Print("\n")
			continue
		}
		if line == "" {
			continue
		}
		// Print each of the 8 lines (height) of ASCII art
		for row := 0; row < charHeight; row++ {
			for _, ch := range line {
				if charLines, ok := bannerMap[ch]; ok {
					fmt.Print(charLines[row])
				} else {
					// Unknown character fallback (use width of a space character)
					fmt.Print(strings.Repeat(" ", len(bannerMap[' '][row])))
				}
			}
			if row < charHeight-1 {
				fmt.Println()
			}
		}

		// if i < len(lines)-1 {
		// 	fmt.Print("\n")
		// }
	}
	fmt.Println()
}
