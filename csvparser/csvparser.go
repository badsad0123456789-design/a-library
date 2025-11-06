package csvparser

import (
	"io"
)

type CSVParser struct {
	lastLine string
	fields   []string
}

type CSVParserInterface interface {
	ReadLine(r io.Reader) (string, error)
	GetField(n int) (string, error)
	GetNumberOfFields() int
}

func (cp *CSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(cp.fields) {
		return "", ErrFieldCount
	}
	return cp.fields[n], nil
}

func (cp *CSVParser) GetNumberOfFields() int {
	return len(cp.fields)
}
