package utilities

// IsPrintableASCII checks whether all characters in the input string
// are within the printable ASCII range (from 32 to 126).
func IsPrintableASCII(s string) bool {
	for _, r := range s { // iterate over each rune in the string
		if r < 32 || r > 126 { // if rune is outside printable ASCII range
			return false // return false immediately
		}
	}
	return true // all runes are printable ASCII return true
}
