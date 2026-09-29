package model

import (
	"fmt"

	fpdf "github.com/nmaupu/airbnb-invoice-generator/pdf"
	"golang.org/x/text/currency"
)

var (
	colorTitle     = NewColor(0x00, 0x00, 0x00)
	colorHeader    = NewColor(0x0d, 0x2f, 0x59)
	colorContent   = NewColor(0x00, 0x00, 0x00)
	colorGray      = NewColor(0xde, 0xde, 0xde)
	colorLightGray = NewColor(0xf0, 0xf0, 0xf0)
	colorWhite     = NewColor(0xff, 0xff, 0xff)

	font            = "Arial"
	langInvoice     = "Facture de location saisonnière"
	langInvoiceDate = "Date de facturation"
	langFrom        = "Émetteur"
	langTo          = "Client"
	langReference   = "Référence"

	fromToBoxWidth  = float64(90)
	fromToBoxHeight = float64(30)
)

func outputPDF(filename string, cfg Config, invoice Invoice) error {
	pdf := fpdf.New(fpdf.OrientationPortrait, "mm", "A4", "")
	pdf.SetTopMargin(30)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Footer
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetX(0)
		pdf.SetFont(font, "", 6)
		pdf.CellFormatTransparent(210, 5, tr(cfg.Footer.String()), fpdf.BorderNone, fpdf.LnRight, fpdf.AlignCenter)
	})

	pdf.AddPage()

	// Logo - Title
	pdf.SetFont(font, "B", 16)
	pdf.SetTextColor(colorTitle.Get())
	pdf.SetX(40)
	pdf.SetY(10)
	pdf.CellFormatTransparent(100, 8, tr(cfg.Title), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.SetFont(font, "I", 7)
	pdf.CellFormatTransparent(100, 3, tr(cfg.Listing.Address), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	txt := fmt.Sprintf("%s %s", cfg.Listing.PostCode, cfg.Listing.City)
	pdf.CellFormatTransparent(100, 3, tr(txt), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)

	// Invoice num
	pdf.SetFont(font, "B", 10)
	pdf.SetTextColor(colorHeader.Get())
	pdf.SetY(10)
	pdf.SetX(150)
	txt = fmt.Sprintf("%s %s", langInvoice, invoice.GetNumber(cfg.InvoicePrefix))
	pdf.CellFormatTransparent(50, 4, tr(txt), fpdf.BorderNone, fpdf.LnRight, fpdf.AlignRight)

	pdf.Ln(5)

	// Invoice date
	pdf.SetFont(font, "", 5)
	pdf.SetX(150)
	txt = fmt.Sprintf("%s: %s", langInvoiceDate, invoice.GetDateAsString())
	pdf.CellFormatTransparent(50, 2.3, tr(txt), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignRight)

	pdf.Ln(15)

	fromToY := pdf.GetY()

	// From content
	pdf.SetFont(font, "I", 5)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.SetX(10)
	pdf.CellFormatTransparent(fromToBoxWidth, 2.6, tr(langFrom), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.SetFont(font, "", 6)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(10)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorGray.Get())
	pdf.CellFormatFill(fromToBoxWidth, fromToBoxHeight, "", fpdf.BorderNone, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(12, fromToY+5)

	// name
	pdf.SetFont(font, "B", 8)
	pdf.SetTextColor(colorHeader.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Name), fpdf.BorderNone, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// address
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Address), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(fmt.Sprintf("%s %s", cfg.From.PostCode, cfg.From.City)), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// contact infos
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Phone), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Email), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)

	// To content
	pdf.SetFont(font, "I", 5)
	pdf.SetY(fromToY)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 2.6, tr(langTo), fpdf.BorderNone, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetFont(font, "", 7)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, fromToBoxHeight, "", fpdf.BorderAll, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(112, fromToY+5)
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(invoice.Guest), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)

	// client address lines, keep only what fits in the box
	maxClientAddressLines := 4
	clientAddressLines := invoice.ClientAddress
	if len(clientAddressLines) > maxClientAddressLines {
		clientAddressLines = clientAddressLines[:maxClientAddressLines]
	}
	for _, line := range clientAddressLines {
		pdf.Ln(0.5)
		pdf.SetX(112)
		pdf.CellFormatTransparent(fromToBoxWidth, 2.6, tr(line), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	}

	if invoice.Reference != "" {
		pdf.Ln(1)
		pdf.SetX(112)
		pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(fmt.Sprintf("%s: %s", langReference, invoice.Reference)), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignLeft)
	}

	pdf.SetY(fromToY + fromToBoxHeight)
	pdf.Ln(10)

	// Table with invoice content
	headers := []struct {
		header string
		w, h   float64
		align  string
		ln     int
	}{
		{
			header: "Désignation",
			w:      100,
			h:      5,
			align:  fpdf.AlignLeft,
			ln:     fpdf.LnRight,
		},
		{
			header: "P.U.",
			w:      20,
			h:      5,
			align:  fpdf.AlignRight,
			ln:     fpdf.LnRight,
		},
		{
			header: "Qté",
			w:      20,
			h:      5,
			align:  fpdf.AlignRight,
			ln:     fpdf.LnRight,
		},
		{
			header: "Total",
			w:      50,
			h:      5,
			align:  fpdf.AlignRight,
			ln:     fpdf.LnNextLine,
		},
	}

	for _, h := range headers {
		pdf.CellFormatTransparent(h.w, h.h, tr(h.header), fpdf.BorderAll, h.ln, h.align)
	}

	cur := currency.MustParseISO(invoice.Currency)
	currencySymbol := currency.Symbol(cur)
	tablesMaxNbLines := 25
	nbEntries := len(invoice.Entries)
	fillerEntries := make([]InvoiceEntry, tablesMaxNbLines-nbEntries)
	for _, e := range append(invoice.Entries, fillerEntries...) {
		for i := range len(headers) {
			txt = ""
			b := fpdf.BorderLeft
			ln := fpdf.LnRight
			align := fpdf.AlignRight
			switch i {
			case 0:
				txt = e.Name
				align = fpdf.AlignLeft
			case 1:
				if e.Quantity > 0 {
					txt = fmt.Sprintf("%0.2f %s", e.UnitPrice, currencySymbol)
				}
			case 2:
				if e.Quantity > 0 {
					txt = fmt.Sprintf("%d", e.Quantity)
				}
			case 3:
				if e.Quantity > 0 {
					txt = fmt.Sprintf("%0.2f %s", e.UnitPrice*float64(e.Quantity), currencySymbol)
				}
				b = fpdf.BorderLeft + fpdf.BorderRight
				ln = fpdf.LnNextLine
			}
			pdf.CellFormatTransparent(headers[i].w, headers[i].h, tr(txt), b, ln, align)
		}
	}
	pdf.CellFormatTransparent(190, 0, "", fpdf.BorderBottom, fpdf.LnBelow, fpdf.AlignRight)

	pdf.Ln(3)

	// Total box
	pdf.SetX(110)
	pdf.SetFont(font, "", 10)
	pdf.SetFillColor(colorLightGray.R, colorLightGray.G, colorLightGray.B)
	pdf.CellFormatFill(60, 5, tr("Total TTC"), fpdf.BorderNone, fpdf.LnRight, fpdf.AlignLeft)
	pdf.CellFormatFill(30, 5, tr(fmt.Sprintf("%0.2f %s", invoice.Entries.SumAllTaxesIncluded(), currencySymbol)), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignRight)

	pdf.Ln(20)
	pdf.SetFont(font, "I", 8)
	pdf.CellFormatTransparent(190, 3, tr("TVA non applicable, article 293B du CGI"), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignRight)
	if invoice.OccupancyTaxes > 0 {
		txt = fmt.Sprintf("Taxes de séjour facturées et reversées aux collectivités locales pour un montant de %0.2f %s", invoice.OccupancyTaxes, currencySymbol)
		pdf.CellFormatTransparent(190, 3, tr(txt), fpdf.BorderNone, fpdf.LnBelow, fpdf.AlignRight)
	}

	return pdf.OutputFileAndClose(filename)
}
