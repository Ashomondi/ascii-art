package ascii

import "strings"

func RenderText(text string, banner map[rune][]string) []string {
	// "" → print nothing
	if text == "" {
		return []string{}
	}

	lines := strings.Split(text, "\n")
	output := []string{}

	for i, line := range lines {
		// Empty line: just add a blank line
		if line == "" {
			output = append(output, "")
			continue
		}

		// Render ASCII art
		for row := 0; row < charHeight; row++ {
			var sb strings.Builder
			for _, ch := range line {
				sb.WriteString(banner[ch][row])
			}
			output = append(output, sb.String())
		}

		// Add ONE empty line between blocks (not after last)
		if i != len(lines)-1 {
			output = append(output, "")
		}
	}

	return output
}
