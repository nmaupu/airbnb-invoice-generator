package generator

import (
	"fmt"
	"time"

	"github.com/nmaupu/airbnb-invoice-generator/model"
	fpdf "github.com/nmaupu/airbnb-invoice-generator/pdf"
)

var (
	border = fpdf.BorderNone

	colorTitle   = model.NewColor(0x00, 0x00, 0x00)
	colorHeader  = model.NewColor(0x0d, 0x2f, 0x59)
	colorContent = model.NewColor(0x00, 0x00, 0x00)
	colorGray    = model.NewColor(0xde, 0xde, 0xde)
	colorWhite   = model.NewColor(0xff, 0xff, 0xff)

	font            = "Arial"
	langInvoice     = "Facture"
	langInvoiceDate = "Date de facturation"
	invoiceDate     = time.Now()
	invoiceNum      = "0001"
)

func OutputFile(filename string) error {
	pdf := fpdf.New(fpdf.OrientationPortrait, "mm", "A4", "")
	pdf.SetTopMargin(30)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Footer
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetX(0)
		pdf.SetFont(font, "", 6)
		footer := "Entreprise Individuelle (EI) - SIRET: 79519336600023 - NAF-APE: 6820A"
		pdf.CellFormatTransparent(210, 5, tr(footer), border, fpdf.LnRight, fpdf.AlignCenter)
	})

	pdf.AddPage()

	// Logo - Title
	pdf.SetFont(font, "B", 16)
	pdf.SetTextColor(colorTitle.Get())
	pdf.SetX(40)
	pdf.SetY(10)
	title := "Le Petit Audonien"
	pdf.CellFormatTransparent(100, 8, tr(title), border, fpdf.LnBelow, fpdf.AlignLeft)

	// Invoice num
	pdf.SetFont(font, "B", 10)
	pdf.SetTextColor(colorHeader.Get())
	pdf.SetY(10)
	pdf.SetX(150)
	txt := fmt.Sprintf("%s F-LPA-%s-%s", langInvoice, invoiceDate.Format("200601"), invoiceNum)
	pdf.CellFormatTransparent(50, 4, tr(txt), border, fpdf.LnRight, fpdf.AlignRight)

	pdf.Ln(5)

	// Invoice date
	pdf.SetFont(font, "", 5)
	pdf.SetX(150)
	txt = fmt.Sprintf("%s: %s", langInvoiceDate, invoiceDate.Format("02/01/2006"))
	pdf.CellFormatTransparent(50, 2.3, tr(txt), border, fpdf.LnRight, fpdf.AlignRight)

	pdf.Ln(10)

	fromToY := pdf.GetY()

	// From content
	pdf.SetFont(font, "I", 5)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.SetX(10)
	pdf.CellFormatTransparent(90, 2.6, tr("Émetteur"), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.SetFont(font, "", 6)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(10)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorGray.Get())
	pdf.CellFormatFill(90, 30, "", border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(12, fromToY+5)
	name := "Nicolas Maupu - Marianne Affolter"
	addr1 := "16 rue du Progrès"
	addr2 := "93400 Saint-Ouen"
	phone := "Tél: +33 6 21 55 15 34"
	email := "E-mail: progres@maupu.org"

	// name
	pdf.SetFont(font, "B", 8)
	pdf.SetTextColor(colorHeader.Get())
	pdf.CellFormatTransparent(90, 3, tr(name), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// address
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(90, 3, tr(addr1), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(90, 3, tr(addr2), border, fpdf.LnBelow, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(12)

	// contact infos
	pdf.CellFormatTransparent(90, 3, tr(phone), border, fpdf.LnBelow, fpdf.AlignLeft)
	pdf.CellFormatTransparent(90, 3, tr(email), border, fpdf.LnBelow, fpdf.AlignLeft)

	// To content
	pdf.SetFont(font, "I", 5)
	pdf.SetY(fromToY)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(90, 2.6, tr("Client"), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetFont(font, "", 7)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormatTransparent(90, 30, "", fpdf.BorderAll, fpdf.LnRight, fpdf.AlignLeft)

	pdf.SetXY(112, fromToY+5)
	name = "Lily Parker"
	resaRef := "Référence: HMQ3NE5B3H"
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormatTransparent(90, 3, tr(name), border, fpdf.LnRight, fpdf.AlignLeft)

	pdf.Ln(4)
	pdf.SetX(112)

	pdf.CellFormatTransparent(90, 3, tr(resaRef), border, fpdf.LnRight, fpdf.AlignLeft)

	return pdf.OutputFileAndClose(filename)
}
