package model

import (
	"fmt"
	"path"
	"strings"
	"time"
)

type Invoice struct {
	Date         time.Time
	Number       int
	NumberSuffix string
	Guest        string
	// ClientAddress holds optional free-form address lines displayed under the guest name
	ClientAddress  []string
	Reference      string
	Currency       string
	OccupancyTaxes float64
	DateBegin      time.Time
	DateEnd        time.Time

	Entries InvoiceEntries
}

type InvoiceEntry struct {
	// Name is the detail corresponding to this entry
	Name string
	// UnitPrice is the price with taxes included
	UnitPrice float64
	// Quantity is the number of UnitPrice
	Quantity int
	// VAT is the taxes rate
	VAT float64
}

type InvoiceEntries []InvoiceEntry

// NewAirbnbInvoice creates a new invoice with or without service fees (platform fees + cohost fees)
func NewAirbnbInvoice(
	invoiceNum int,
	invoiceNumSuffix string,
	date time.Time,
	guest string,
	ref string,
	currency string,
	pricePerNight float64,
	cleaningFee float64,
	linenFee float64,
	occupancyTaxes float64,
	dateBegin time.Time,
	dateEnd time.Time,
	serviceFee float64,
	cohostFee float64,
	includeServiceFee bool,
	includeOccupancyTaxes bool,
) Invoice {
	stayDuration := dateEnd.Sub(dateBegin)
	entries := []InvoiceEntry{}
	entries = append(entries, InvoiceEntry{
		Name:      fmt.Sprintf("Hébergement du %s au %s", dateBegin.Format("02/01/2006"), dateEnd.Format("02/01/2006")),
		UnitPrice: pricePerNight,
		Quantity:  int(stayDuration.Hours() / 24),
	})
	if cleaningFee != 0 {
		entries = append(entries, InvoiceEntry{
			Name:      "Frais de ménage",
			UnitPrice: cleaningFee,
			Quantity:  1,
		})
	}
	if linenFee != 0 {
		entries = append(entries, InvoiceEntry{
			Name:      "Frais linge",
			UnitPrice: linenFee,
			Quantity:  1,
		})
	}
	if includeServiceFee {
		if cohostFee != 0 {
			entries = append(entries, InvoiceEntry{
				Name:      "Frais de co-hôte",
				UnitPrice: cohostFee,
				Quantity:  1,
			})
		}
		entries = append(entries, InvoiceEntry{
			Name:      "Frais Airbnb (3%)",
			UnitPrice: serviceFee * -1,
			Quantity:  1,
			VAT:       20,
		})
	}

	if includeOccupancyTaxes {
		entries = append(entries, InvoiceEntry{
			Name:      "Taxe de séjour",
			UnitPrice: occupancyTaxes,
			Quantity:  1,
		})
	}

	return Invoice{
		Number:         invoiceNum,
		NumberSuffix:   invoiceNumSuffix,
		Date:           date,
		Guest:          guest,
		Reference:      ref,
		Currency:       currency,
		OccupancyTaxes: occupancyTaxes,
		Entries:        entries,
	}
}

func (i Invoice) GetNumber(prefix string) string {
	return fmt.Sprintf("%s%s-%04d%s",
		prefix,
		i.Date.Format("200601"),
		i.Number,
		i.NumberSuffix,
	)
}

func (i Invoice) GetDateAsString() string {
	return i.Date.Format("02/01/2006")
}

func (i Invoice) GeneratePDF(config Config, outputDir string) error {
	filename := fmt.Sprintf("%s-%s.pdf", i.Date.Format("2006-01-02"), strings.ReplaceAll(i.Reference, "/", "-"))
	return outputPDF(path.Join(outputDir, filename), config, i)
}

func (entries InvoiceEntries) SumAllTaxesIncluded() float64 {
	sum := float64(0)
	for _, e := range entries {
		sum += float64(e.Quantity) * e.UnitPrice

	}
	return sum
}
