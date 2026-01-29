package ascii

import (
	"fmt"
	"strings"
)

const (
	firstASCII = 32
	charHeight = 8
)

// LoadBanner parses banner data into a map of rune → ASCII art
func LoadBanner(data []byte) (map[rune][]string, error) {
	lines := strings.Split(string(data), "\n")

	// 🔹 Skip any leading empty lines at the start of the banner
	start := 0
	for start < len(lines) && lines[start] == "" {
		start++
	}

	// 🔹 Total expected lines: (charHeight + 1) per character
	expectedLines := (126 - firstASCII + 1) * (charHeight + 1)
	if len(lines[start:]) < expectedLines {
		return nil, fmt.Errorf("invalid banner file format")
	}

	banner := make(map[rune][]string)
	index := start

	// 🔹 Parse each character from firstASCII to 126
	for r := firstASCII; r <= 126; r++ {
		charLines := make([]string, 0, charHeight)
		for i := 0; i < charHeight; i++ {
			charLines = append(charLines, lines[index])
			index++
		}
		banner[rune(r)] = charLines
		index++ // skip the separator empty line
	}

	return banner, nil
}
