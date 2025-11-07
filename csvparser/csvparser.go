package csvparser

import (
	"a-library-for-others/internal/tools"
	"io"

	custom_errors "a-library-for-others/internal/errors"
)

type CSVParserFields struct {
	fields []string
}

func (c *CSVParserFields) ReadLine(r io.Reader) (string, error) {
	var lineBytes []byte
	buf := make([]byte, 1)
	for {
		_, err := r.Read(buf)
		if err != nil {
			if err == io.EOF {
				if len(lineBytes) > 0 {
					break
				}
				return "", io.EOF
			}
			return "", err
		}

		if buf[0] == '\n' {
			break
		}
		lineBytes = append(lineBytes, buf[0])
	}

	if len(lineBytes) > 0 && lineBytes[len(lineBytes)-1] == '\r' {
		lineBytes = lineBytes[:len(lineBytes)-1]
	}
	clearLine := string(lineBytes)

	parsedFields, err := tools.ParseCSVLine(clearLine)
	if err != nil {
		c.fields = nil
		return "", custom_errors.ErrQuote
	}

	c.fields = parsedFields
	return clearLine, nil
}

func (c *CSVParserFields) GetField(n int) (string, error) {
	if n < 0 || n >= len(c.fields) {
		return "", custom_errors.ErrFieldCount
	}
	return c.fields[n], nil
}

func (c *CSVParserFields) GetNumberOfFields() int {
	return len(c.fields)
}
