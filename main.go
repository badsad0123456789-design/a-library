package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	ErrQuote      = errors.New("excess or missing \" in quoted-field")
	ErrFieldCount = errors.New("wrong number of fields")
)

type CSVParser struct {
	lastLine string
	fields   []string
}

func (cp *CSVParser) ReadLine(r io.Reader) (string, error) {
	reader := bufio.NewReader(r)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	line = strings.TrimRight(line, "\r\n")

	if strings.Count(line, "\"")%2 != 0 {
		return "", ErrQuote
	}

	cp.lastLine = line
	cp.fields = parseCSVLine(line)
	return line, nil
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

func main() {
	file, err := os.Open("example.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var csvparser CSVParser

	for {
		line, err := csvparser.ReadLine(file)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("Error reading line:", err)
			return
		}
		fmt.Println("Read line:", line)

		for i := 0; i < csvparser.GetNumberOfFields(); i++ {
			field, err := csvparser.GetField(i)
			if err != nil {
				fmt.Println("Error getting field:", err)
				return
			}
			fmt.Printf("field %d: %s\n", i+1, field)
		}
	}
}
