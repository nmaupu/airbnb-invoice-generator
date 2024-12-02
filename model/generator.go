package model

import (
	"fmt"

	fpdf "github.com/nmaupu/airbnb-invoice-generator/pdf"
	"golang.org/x/text/currency"
)

var (
	border = fpdf.BorderNone

	colorTitle   = NewColor(0x00, 0x00, 0x00)
	colorHeader  = NewColor(0x0d, 0x2f, 0x59)
	colorContent = NewColor(0x00, 0x00, 0x00)
	colorGray    = NewColor(0xde, 0xde, 0xde)
	colorWhite   = NewColor(0xff, 0xff, 0xff)

	font            = "Arial"
	langInvoice     = "Facture"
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
		pdf.CellFormatTransparent(210, 5, tr(cfg.Footer.String()), border, fpdf.LnRight, fpdf.AlignCenter)
	})

	pdf.AddPage()

	// Logo - Title
	pdf.SetFont(font, "B", 16)
	pdf.SetTextColor(colorTitle.Get())
	pdf.SetX(40)
	pdf.SetY(10)
	pdf.CellFormatTransparent(100, 8, tr(cfg.Title), border, fpdf.LnBelow, fpdf.AlignLeft)

	// Invoice num
	pdf.SetFont(font, "B", 10)
	pdf.SetTextColor(colorHeader.Get())
	pdf.SetY(10)
	pdf.SetX(150)
	txt := fmt.Sprintf("%s %s", langInvoice, invoice.GetNumber(cfg.InvoicePrefix))
	pdf.CellFormatTransparent(50, 4, tr(txt), border, fpdf.LnRight, fpdf.AlignRight)

	pdf.Ln(5)

	// Invoice date
	pdf.SetFont(font, "", 5)
	pdf.SetX(150)
	txt = fmt.Sprintf("%s: %s", langInvoiceDate, invoice.GetDateAsString())
	pdf.CellFormatTransparent(50, 2.3, tr(txt), border, fpdf.LnRight, fpdf.AlignRight)

	pdf.Ln(10)

	fromToY := pdf.GetY()

	// From content
	pdf.SetFont(font, "I", 5)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.SetX(10)
	pdf.CellFormatTransparent(fromToBoxWidth, 2.6, tr(langFrom), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.SetFont(font, "", 6)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(10)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorGray.Get())
	pdf.CellFormatFill(fromToBoxWidth, fromToBoxHeight, "", border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(12, fromToY+5)

	// name
	pdf.SetFont(font, "B", 8)
	pdf.SetTextColor(colorHeader.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Name), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// address
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Address), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(fmt.Sprintf("%s %s", cfg.From.PostCode, cfg.From.City)), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// contact infos
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Phone), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(cfg.From.Email), border, fpdf.LnBelow, fpdf.AlignLeft)

	// To content
	pdf.SetFont(font, "I", 5)
	pdf.SetY(fromToY)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 2.6, tr(langTo), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetFont(font, "", 7)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, fromToBoxHeight, "", fpdf.BorderAll, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(112, fromToY+5)
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(invoice.Guest), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(112)

	pdf.CellFormatTransparent(fromToBoxWidth, 3, tr(fmt.Sprintf("%s: %s", langReference, invoice.Reference)), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetY(fromToY + fromToBoxHeight)
	pdf.Ln(10)

	headers := []struct {
		header string
		w, h   float64
	}{
		{
			header: "Désignation",
			w:      100,
			h:      5,
		},
		{
			header: "P.U.",
			w:      30,
			h:      5,
		},
		{
			header: "Qté",
			w:      30,
			h:      5,
		},
		{
			header: "Total",
			w:      30,
			h:      5,
		},
	}

	for _, h := range headers {
		pdf.CellFormatTransparent(h.w, h.h, tr(h.header), fpdf.BorderAll, fpdf.LnRight, fpdf.AlignCenter)
	}

	pdf.Ln(5)

	cur := currency.MustParseISO(invoice.Currency)
	currencySymbol := currency.Symbol(cur)
	for _, e := range invoice.Entries {
		for i := 0; i < len(headers); i++ {
			txt := ""
			b := fpdf.BorderLeft
			switch i {
			case 0:
				txt = e.Name
			case 1:
				txt = fmt.Sprintf("%0.2f %s", e.UnitPrice, currencySymbol)
			case 2:
				txt = fmt.Sprintf("%d", e.Quantity)
			case 3:
				txt = fmt.Sprintf("%0.2f %s", e.UnitPrice*float64(e.Quantity), currencySymbol)
				b = fpdf.BorderLeft + fpdf.BorderRight
			}
			pdf.CellFormatTransparent(headers[i].w, headers[i].h, tr(txt), b, fpdf.LnRight, fpdf.AlignLeft)
		}
		pdf.Ln(3)
	}

	return pdf.OutputFileAndClose(filename)
}
