package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"ascii-art/loader"
	"ascii-art/printer"
)

func main() {
	// ascii-art logic
	if len(os.Args) != 2 {
		fmt.Println("Error: Incorrect number of arguments. Expected [1], but received [" + strconv.Itoa(len(os.Args)-1) + "].\nPlease check the usage instructions.")
		return
	}

	input := os.Args[1]
	input = strings.ReplaceAll(input, `\n`, "\n") // convert all lieral "/" + "n" to newline byte characters
	if input == "" {
		return
	}

	if input == "\n" {
		fmt.Println("")
		return
	}

	banner := "standard"

	// ascii-art-fs (accepting only two arguments)
	// if len(os.Args) != 3 {
	// 	fmt.Println("Error: Incorrect number of arguments. Expected [2], but received [" + strconv.Itoa(len(os.Args)-1) + "].\nPlease check the usage instructions.")
	// 	return
	// }

	// str := os.Args[1]
	// banner := os.Args[2]

	bannerMap, err := loader.LoadBanner("banners/" + banner + ".txt")
	if err != nil {
		fmt.Println("Error loading banner:", err)
		return
	}

	input = strings.ReplaceAll(input, `\n`, "\n")

	// Display some text with the banner map
	printer.PrintBanner(input, bannerMap)
}
