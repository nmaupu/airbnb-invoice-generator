package main

import (
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/nmaupu/airbnb-invoice-generator/model"
)

var (
	border = "0"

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

func main() {

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTopMargin(30)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Footer
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetX(0)
		pdf.SetFont(font, "", 6)
		footer := "Entreprise Individuelle (EI) - SIRET: 79519336600023 - NAF-APE: 6820A"
		pdf.CellFormat(210, 5, tr(footer), border, 0, "C", false, 0, "")
	})

	pdf.AddPage()

	// Logo - Title
	pdf.SetFont(font, "B", 16)
	pdf.SetTextColor(colorTitle.Get())
	pdf.SetX(40)
	pdf.SetY(10)
	title := "Le Petit Audonien"
	pdf.CellFormat(100, 8, tr(title), border, 2, "L", false, 0, "")

	// Invoice num
	pdf.SetHomeXY()
	pdf.SetFont(font, "B", 10)
	pdf.SetTextColor(colorHeader.Get())
	pdf.SetY(10)
	pdf.SetX(150)
	txt := fmt.Sprintf("%s F-LPA-%s-%s", langInvoice, invoiceDate.Format("200601"), invoiceNum)
	pdf.CellFormat(50, 4, tr(txt), border, 0, "R", false, 0, "")

	pdf.Ln(5)

	// Invoice date
	pdf.SetFont(font, "", 5)
	pdf.SetX(150)
	txt = fmt.Sprintf("%s: %s", langInvoiceDate, invoiceDate.Format("02/01/2006"))
	pdf.CellFormat(50, 2.3, tr(txt), border, 0, "R", false, 0, "")

	pdf.Ln(10)

	fromToY := pdf.GetY()

	// From content
	pdf.SetFont(font, "I", 5)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.SetX(10)
	pdf.CellFormat(90, 2.6, tr("Émetteur"), border, 2, "L", true, 0, "")

	pdf.SetFont(font, "", 6)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(10)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorGray.Get())
	pdf.CellFormat(90, 30, "", border, 0, "L", true, 0, "")

	pdf.SetXY(12, fromToY+5)
	name := "Nicolas Maupu - Marianne Affolter"
	addr1 := "16 rue du Progrès"
	addr2 := "93400 Saint-Ouen"
	phone := "Tél: +33 6 21 55 15 34"
	email := "E-mail: progres@maupu.org"

	// name
	pdf.SetFont(font, "B", 8)
	pdf.SetTextColor(colorHeader.Get())
	pdf.CellFormat(90, 3, tr(name), border, 0, "L", false, 0, "")

	pdf.Ln(4)
	pdf.SetX(12)

	// address
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormat(90, 3, tr(addr1), border, 2, "L", false, 0, "")
	pdf.CellFormat(90, 3, tr(addr2), border, 0, "L", false, 0, "")

	pdf.Ln(4)
	pdf.SetX(12)

	// contact infos
	pdf.CellFormat(90, 3, tr(phone), border, 2, "L", false, 0, "")
	pdf.CellFormat(90, 3, tr(email), border, 0, "L", false, 0, "")

	// To content
	pdf.SetFont(font, "I", 5)
	pdf.SetY(fromToY)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormat(90, 2.6, tr("Client"), border, 0, "L", true, 0, "")

	pdf.SetFont(font, "", 7)
	pdf.SetY(fromToY + 2.7)
	pdf.SetX(110)
	pdf.SetTextColor(colorContent.Get())
	pdf.SetFillColor(colorWhite.Get())
	pdf.CellFormat(90, 30, "", "1", 0, "L", true, 0, "")

	pdf.SetXY(112, fromToY+5)
	name = "Lily Parker"
	resaRef := "Référence: HMQ3NE5B3H"
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(colorContent.Get())
	pdf.CellFormat(90, 3, tr(name), border, 0, "L", false, 0, "")

	pdf.Ln(4)
	pdf.SetX(112)

	pdf.CellFormat(90, 3, tr(resaRef), border, 0, "L", false, 0, "")

	err := pdf.OutputFileAndClose("hello.pdf")
	if err != nil {
		panic(err)
	}
}
