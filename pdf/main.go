package model

import "github.com/go-pdf/fpdf"

const (
	AlignCenter = "C"
	AlignLeft   = "L"
	AlignRight  = "R"

	LnRight    = 0
	LnNextLine = 1
	LnBelow    = 2

	BorderNone   = "0"
	BorderAll    = "1"
	BorderLeft   = "L"
	BorderRight  = "R"
	BorderTop    = "T"
	BorderBottom = "B"

	OrientationPortrait  = "P"
	OrientationLandscape = "L"
)

type PDF struct {
	*fpdf.Fpdf
}

func New(orientation string, unit string, pageFormat string, fontDir string) *PDF {
	return &PDF{
		Fpdf: fpdf.New(orientation, unit, pageFormat, fontDir),
	}
}

func (p *PDF) CellFormatFill(w, h float64, txt string, border string, ln int, align string) {
	p.CellFormat(w, h, txt, border, ln, align, true, 0, "")
}

func (p *PDF) CellFormatTransparent(w, h float64, txt string, border string, ln int, align string) {
	p.CellFormat(w, h, txt, border, ln, align, false, 0, "")
}
