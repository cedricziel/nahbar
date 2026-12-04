package pdf

import (
	_ "embed"

	"github.com/go-pdf/fpdf"
)

// Liberation Sans (SIL OFL 1.1, see fonts/LICENSE-Liberation.txt) is embedded
// so umlauts, ß and € render as written; the fpdf core fonts only cover cp1252.
var (
	//go:embed fonts/LiberationSans-Regular.ttf
	fontRegular []byte
	//go:embed fonts/LiberationSans-Bold.ttf
	fontBold []byte
)

const fontFamily = "LiberationSans"

// newDocument starts an A4 portrait document with the embedded fonts and the
// shared margins.
func newDocument(title, author string, bottomMargin float64) *fpdf.Fpdf {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.AddUTF8FontFromBytes(fontFamily, "", fontRegular)
	doc.AddUTF8FontFromBytes(fontFamily, "B", fontBold)
	doc.SetMargins(20, 18, 20)
	doc.SetAutoPageBreak(true, bottomMargin)
	doc.SetTitle(title, true)
	doc.SetAuthor(author, true)
	doc.SetCreator("Matthias API", true)
	doc.AddPage()
	return doc
}
