package ascii

import "strings"

func RenderText(text string, banner map[rune][]string) []string {
	if text == "" {
		return []string{}
	}

	lines := strings.Split(text, "\n")
	output := []string{}

	for i := 0; i < len(lines); i++ {
		line := lines[i]

		// Skip multiple consecutive empty lines: only one blank line
		if line == "" {
			// Only append a blank line if previous line in output is not blank
			if len(output) == 0 || output[len(output)-1] != "" {
				output = append(output, "")
			}
			continue
		}

		// Render the word/line
		for row := 0; row < charHeight; row++ {
			var sb strings.Builder
			for _, ch := range line {
				sb.WriteString(banner[ch][row])
			}
			output = append(output, sb.String())
		}
	}

	return output
}
