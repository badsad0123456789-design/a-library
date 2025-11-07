package csvparser

import "a-library/csvparser/errors"

func ParseCSVLine(line string) ([]string, error) {
	if len(line) == 0 {
		return []string{}, nil
	}
	var fields []string
	var currentField []byte
	inQuotes := false
	for i := 0; i < len(line); i++ {
		char := line[i]

		if inQuotes {
			if char == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					currentField = append(currentField, '"')
					i++
				} else {
					inQuotes = false
				}
			} else {
				currentField = append(currentField, char)
			}
		} else {
			switch char {
			case '"':
				if len(currentField) > 0 {
					return nil, errors.ErrQuote
				}
				inQuotes = true
			case ',':
				fields = append(fields, string(currentField))
				currentField = []byte{}
			default:
				currentField = append(currentField, char)
			}
		}
	}
	if inQuotes {
		return nil, errors.ErrQuote
	}
	fields = append(fields, string(currentField))
	return fields, nil
}
