package csvparser

import (
	"io"
)

type CSVParser struct {
	fields     []string
	reader     io.Reader
	buffer     []byte
	pos        int
	bufferSize int
}

func (c *CSVParser) ReadLine(r io.Reader) (string, error) {
	// Если reader еще не установлен, сохраняем его
	if c.reader == nil {
		c.reader = r
		c.buffer = make([]byte, 1024)
		c.pos = 0
		c.bufferSize = 0
	}

	var lineBytes []byte

	for {
		// Если буфер пустой или мы дошли до конца буфера, читаем новую порцию данных
		if c.pos >= c.bufferSize {
			n, err := c.reader.Read(c.buffer)
			if err != nil {
				if err == io.EOF {
					if len(lineBytes) > 0 {
						break
					}
					return "", io.EOF
				}
				return "", err
			}
			c.bufferSize = n
			c.pos = 0

			if n == 0 {
				if len(lineBytes) > 0 {
					break
				}
				return "", io.EOF
			}
		}

		char := c.buffer[c.pos]
		c.pos++

		if char == '\n' {
			break
		}

		if char == '\r' {
			if c.pos < c.bufferSize && c.buffer[c.pos] == '\n' {
				c.pos++
			}
			break
		}

		lineBytes = append(lineBytes, char)
	}

	clearLine := string(lineBytes)

	// Проверка кавычек
	if countQuotes(clearLine)%2 != 0 {
		c.fields = nil
		return "", ErrQuote
	}

	parsedFields, err := ParseCSVLine(clearLine)
	if err != nil {
		c.fields = nil
		return "", err
	}

	c.fields = parsedFields
	return clearLine, nil
}

func countQuotes(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			count++
		}
	}
	return count
}

func (c *CSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(c.fields) {
		return "", ErrFieldCount
	}
	return c.fields[n], nil
}

func (c *CSVParser) GetNumberOfFields() int {
	if c.fields == nil {
		return 0
	}
	return len(c.fields)
}
