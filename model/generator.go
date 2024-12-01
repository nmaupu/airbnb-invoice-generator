package model

import (
	"fmt"

	fpdf "github.com/nmaupu/airbnb-invoice-generator/pdf"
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
	pdf.CellFormatTransparent(90, 2.6, tr(langFrom), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.SetFont(font, "", 6)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(10)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorGray.Get())
	pdf.CellFormatFill(90, 30, "", border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(12, fromToY+5)

	// name
	pdf.SetFont(font, "B", 8)
	pdf.SetTextColor(colorHeader.Get())
	pdf.CellFormatTransparent(90, 3, tr(cfg.From.Name), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// address
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(90, 3, tr(cfg.From.Address), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(90, 3, tr(fmt.Sprintf("%s %s", cfg.From.PostCode, cfg.From.City)), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// contact infos
	pdf.CellFormatTransparent(90, 3, tr(cfg.From.Phone), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(90, 3, tr(cfg.From.Email), border, fpdf.LnBelow, fpdf.AlignLeft)

	// To content
	pdf.SetFont(font, "I", 5)
	pdf.SetY(fromToY)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(90, 2.6, tr(langTo), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetFont(font, "", 7)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(90, 30, "", fpdf.BorderAll, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(112, fromToY+5)
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(90, 3, tr(invoice.Guest), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(112)

	pdf.CellFormatTransparent(90, 3, tr(fmt.Sprintf("%s: %s", langReference, invoice.Reference)), border, fpdf.LnRight, fpdf.AlignLeft)

	return pdf.OutputFileAndClose(filename)
}
