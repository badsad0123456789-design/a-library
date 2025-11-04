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
	ErrQuote      = errors.New('excess or missing " in quoted-field')
	ErrFieldCount = errors.New("wrong number of fields")
)

type CSVParser struct {
	lastLine     string 
	fields       []string 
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