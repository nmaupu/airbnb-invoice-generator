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
	Currency  string

	Entries []InvoiceEntry
}

type InvoiceEntry struct {
	Name      string
	UnitPrice float64
	Quantity  int
}

func NewAirbnbInvoice(
	invoiceNum int,
	date time.Time,
	guest string,
	ref string,
	currency string,
	nbNights int,
	pricePerNight float64,
	cleaningFee float64,
	serviceFee float64,
	includeServiceFee bool,
) Invoice {
	entries := []InvoiceEntry{}
	entries = append(entries, InvoiceEntry{
		Name:      "Hébergement",
		UnitPrice: pricePerNight,
		Quantity:  nbNights,
	})
	entries = append(entries, InvoiceEntry{
		Name:      "Ménage",
		UnitPrice: cleaningFee,
		Quantity:  1,
	})
	if includeServiceFee {
		entries = append(entries, InvoiceEntry{
			Name:      "Frais Airbnb (3%)",
			UnitPrice: serviceFee * -1,
			Quantity:  1,
		})
	}

	return Invoice{
		Number:    invoiceNum,
		Date:      date,
		Guest:     guest,
		Reference: ref,
		Currency:  currency,
		Entries:   entries,
	}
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
