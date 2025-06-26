package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"ascii-art/loader"
	"ascii-art/printer"
	"ascii-art/utilities"
)

func main() {
	// Check command-line arguments: expect exactly 1 user argument (excluding program name)
	if len(os.Args) != 2 {
		fmt.Println("Error: Incorrect number of arguments. Expected [1], but received [" + strconv.Itoa(len(os.Args)-1) + "].\nPlease check the usage instructions.")
		return
	}

	// Store the input string argument
	input := os.Args[1]

	// If input is empty exit early
	if input == "" {
		return
	}

	// Validate input: ensure all characters are printable ASCII
	if !utilities.IsPrintableASCII(input) {
		fmt.Println("Error: Invalid string.\nPlease enter valid ascii characters.")
		return
	}

	// Replace all literal occurrences of backslash + n (\n) with actual newline characters
	input = strings.ReplaceAll(input, `\n`, "\n")

	// Specify the banner style to use
	banner := "standard"

	// Load the ASCII art banner map from file (Example: "banners/standard.txt")
	bannerMap, err := loader.LoadBanner("banners/" + banner + ".txt")
	if err != nil {
		fmt.Println("Error loading banner:", err)
		return
	}

	// Use the loaded banner map to print the input string as ASCII art
	printer.PrintBanner(input, bannerMap)
}
