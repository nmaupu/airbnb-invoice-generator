package model

import (
	"fmt"
	"path"
	"time"
)

type Invoice struct {
	Date      time.Time
	Number    int
	Guest     string
	Reference string

	Entries []InvoiceEntry
}

type InvoiceEntry struct {
	Name      string
	UnitPrice float64
	Quantity  int
}

func (i Invoice) GetNumber(prefix string) string {
	return fmt.Sprintf("%s%s-%04d",
		prefix,
		i.Date.Format("200601"),
		i.Number,
	)
}

func (i Invoice) GetDateAsString() string {
	return i.Date.Format("02/01/2006")
}

func (i Invoice) GeneratePDF(config Config, outputDir string) error {
	filename := fmt.Sprintf("%s-%s.pdf", i.Date.Format("2006-01-02"), i.Reference)
	return outputPDF(path.Join(outputDir, filename), config, i)
}
