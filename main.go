package main

import (
	"alibrary/csvparser"
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("example.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	parser := &csvparser.CSVParser{}

	for {
		line, err := parser.ReadLine(file)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("Error reading line:", err)
			return
		}
		fmt.Println("Read line:", line)

		for i := 0; i < parser.GetNumberOfFields(); i++ {
			field, err := parser.GetField(i)
			if err != nil {
				fmt.Println("Error getting field:", err)
				return
			}
			fmt.Printf("field %d: %s\n", i+1, field)
		}
	}
}
