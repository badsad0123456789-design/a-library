package csvparser

import (
	"csvparser/errors"
	"csvparser/reader"
	"io"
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

	parsedFields, err := reader.ParseCSVLine(clearLine)
	if err != nil {
		c.fields = nil
		return "", errors.ErrQuote
	}

	c.fields = parsedFields
	return clearLine, nil
}

func (c *CSVParserFields) GetField(n int) (string, error) {
	if n < 0 || n >= len(c.fields) {
		return "", errors.ErrFieldCount
	}
	return c.fields[n], nil
}

func (c *CSVParserFields) GetNumberOfFields() int {
	return len(c.fields)
}
