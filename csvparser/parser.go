package csvparser

func ParseCSVLine(line string) ([]string, error) {
	if len(line) == 0 {
		return []string{""}, nil
	}

	var fields []string
	var currentField []byte
	inQuotes := false
	i := 0

	for i < len(line) {
		char := line[i]

		if inQuotes {
			if char == '"' {
				// Проверяем двойную кавычку
				if i+1 < len(line) && line[i+1] == '"' {
					currentField = append(currentField, '"')
					i += 2
					continue
				} else {
					inQuotes = false
					i++
					continue
				}
			}
			currentField = append(currentField, char)
			i++
		} else {
			switch char {
			case '"':
				inQuotes = true
				i++
			case ',':
				fields = append(fields, string(currentField))
				currentField = []byte{}
				i++
			default:
				currentField = append(currentField, char)
				i++
			}
		}
	}

	// Добавляем последнее поле
	fields = append(fields, string(currentField))

	return fields, nil
}
