package csvparser

import (
	"bufio"
	"io"
	"strings"
)

func (cp *CSVParser) ReadLine(r io.Reader) (string, error) {
	reader := bufio.NewReader(r)

	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	line = strings.TrimSuffix(line, "\r\n")

	if strings.Count(line, "\"")%2 != 0 {
		return "", ErrQuote
	}

	cp.lastLine = line
	cp.fields = parseCSVLine(line)
	return line, nil
}
