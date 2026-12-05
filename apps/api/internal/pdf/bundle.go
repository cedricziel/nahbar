package pdf

import (
	"bytes"
	"fmt"
	"io"

	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/gofpdi"
	realgofpdi "github.com/phpdave11/gofpdi"
)

// Part is one document of a bundle: a PDF, or a JPEG or PNG scan.
type Part struct {
	Title       string
	ContentType string
	Data        []byte
}

// Bundle concatenates the parts into one A4 document. A part it cannot read
// becomes a page that names it, so one broken upload does not sink the bundle.
func Bundle(parts []Part) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.AddUTF8FontFromBytes(fontFamily, "", fontRegular)
	doc.SetAutoPageBreak(false, 0)
	doc.SetCreator("Matthias API", true)
	importer := gofpdi.NewImporter()
	for i, part := range parts {
		switch part.ContentType {
		case "application/pdf":
			if pages, ok := readablePages(part.Data); ok {
				appendPDF(doc, importer, part.Data, pages)
				continue
			}
		case "image/jpeg", "image/png":
			if imageType, ok := readableImage(part); ok {
				appendImage(doc, fmt.Sprintf("part%d", i), imageType, part.Data)
				continue
			}
		}
		appendPlaceholder(doc, part.Title)
	}
	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// readablePages parses the whole PDF once on its own, because the importer
// panics on input it cannot read and would leave the bundle half written.
func readablePages(data []byte) (pages int, ok bool) {
	defer func() {
		if recover() != nil {
			pages, ok = 0, false
		}
	}()
	probe := realgofpdi.NewImporter()
	var rs io.ReadSeeker = bytes.NewReader(data)
	probe.SetSourceStream(&rs)
	pages = probe.GetNumPages()
	for p := 1; p <= pages; p++ {
		probe.ImportPage(p, "/MediaBox")
	}
	return pages, pages > 0
}

func appendPDF(doc *fpdf.Fpdf, importer *gofpdi.Importer, data []byte, pages int) {
	var rs io.ReadSeeker = bytes.NewReader(data)
	for p := 1; p <= pages; p++ {
		tpl := importer.ImportPageFromStream(doc, &rs, p, "/MediaBox")
		size := importer.GetPageSizes()[p]["/MediaBox"]
		w, h := size["w"]*25.4/72, size["h"]*25.4/72
		orientation := "P"
		if w > h {
			orientation = "L"
		}
		doc.AddPageFormat(orientation, fpdf.SizeType{Wd: min(w, h), Ht: max(w, h)})
		importer.UseImportedTemplate(doc, tpl, 0, 0, w, h)
	}
}

func readableImage(part Part) (string, bool) {
	imageType := "PNG"
	if part.ContentType == "image/jpeg" {
		imageType = "JPG"
	}
	probe := fpdf.New("P", "mm", "A4", "")
	probe.RegisterImageOptionsReader("probe", fpdf.ImageOptions{ImageType: imageType}, bytes.NewReader(part.Data))
	return imageType, probe.Ok()
}

// appendImage scales a scan into the printable area of an A4 page.
func appendImage(doc *fpdf.Fpdf, name, imageType string, data []byte) {
	const margin = 10.0
	doc.AddPage()
	info := doc.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: imageType}, bytes.NewReader(data))
	pageW, pageH := doc.GetPageSize()
	maxW, maxH := pageW-2*margin, pageH-2*margin
	w, h := maxW, maxW*info.Height()/info.Width()
	if h > maxH {
		w, h = maxH*info.Width()/info.Height(), maxH
	}
	doc.ImageOptions(name, (pageW-w)/2, margin, w, h, false, fpdf.ImageOptions{ImageType: imageType}, 0, "")
}

func appendPlaceholder(doc *fpdf.Fpdf, title string) {
	doc.AddPage()
	doc.SetFont(fontFamily, "", 12)
	doc.SetXY(20, 30)
	doc.MultiCell(170, 6, "„"+title+"“ konnte nicht in dieses PDF übernommen werden. "+
		"Die Originaldatei liegt dem ZIP-Paket bei.", "", "L", false)
}
