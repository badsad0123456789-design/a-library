package csvparser

import "strings"

func parseCSVLine(line string) []string {
	var fields []string
	var currentField strings.Builder

	inQuotes := false

	for i := 0; i < len(line); i++ {
		char := line[i]

		switch char {
		case '"':
			if inQuotes && i+1 < len(line) && line[i+1] == '"' {
				currentField.WriteByte('"')
				i++
			} else {
				inQuotes = !inQuotes
			}
		case ',':
			if inQuotes {
				currentField.WriteByte(char)
			} else {
				fields = append(fields, currentField.String())
				currentField.Reset()
			}
		default:
			currentField.WriteByte(char)
		}
	}

	fields = append(fields, currentField.String())

	return fields
}
