package csvparser

func NewCSVParser() *CSVParser {
	return &CSVParser{
		buffer: make([]byte, 1024),
	}
}
