package main

import (
	"csvparser/csvparser"
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("\nProcess finished successfully.")
	os.Exit(0)
}

func run() error {
	if len(os.Args) < 2 {
		return errors.New("Usage: go run . <file.csv>")
	}
	filePath := os.Args[1]

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("could not open file %q: %w", filePath, err)
	}
	defer file.Close()

	parser := csvparser.NewCSVParser()
	lineNum := 0

	for {
		lineNum++
		line, err := parser.ReadLine(file)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("failed to process line %d: %w", lineNum, err)
		}

		fmt.Printf("--- Line %d ---\n", lineNum)
		fmt.Printf("Raw line read: %q\n", line)
		numFields := parser.GetNumberOfFields()
		fmt.Printf("Number of fields parsed: %d\n", numFields)

		for i := 0; i < numFields; i++ {
			field, err := parser.GetField(i)
			if err != nil {
				return fmt.Errorf("error getting field %d: %w", i, err)
			}
			fmt.Printf("  Field[%d]: %q\n", i, field)
		}
		fmt.Println()
	}
	return nil
}
