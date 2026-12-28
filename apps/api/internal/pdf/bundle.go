package pdf

import (
	"bytes"
	"fmt"
	"io"
	"runtime"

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
	var sources []*source
	for i, part := range parts {
		switch part.ContentType {
		case "application/pdf":
			if sizes, ok := readablePages(part.Data); ok {
				sources = append(sources, appendPDF(doc, importer, part.Data, sizes)...)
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
	runtime.KeepAlive(sources)
	return buf.Bytes(), nil
}

// readablePages parses the whole PDF once on its own and returns the boxes of
// its pages. The importer panics on input it cannot read and would otherwise
// leave the bundle half written.
func readablePages(data []byte) (sizes map[int]map[string]map[string]float64, ok bool) {
	defer func() {
		if recover() != nil {
			sizes, ok = nil, false
		}
	}()
	probe := realgofpdi.NewImporter()
	var rs io.ReadSeeker = bytes.NewReader(data)
	probe.SetSourceStream(&rs)
	pages := probe.GetNumPages()
	for p := 1; p <= pages; p++ {
		probe.ImportPage(p, "/MediaBox")
	}
	return probe.GetPageSizes(), pages > 0
}

// source is a PDF the importer reads from. The importer remembers a source by
// the address of its reader, so Bundle keeps every source until it is done: a
// freed address could be reused and bring up the pages of another document.
type source struct{ reader io.ReadSeeker }

func appendPDF(doc *fpdf.Fpdf, importer *gofpdi.Importer, data []byte, sizes map[int]map[string]map[string]float64) (sources []*source) {
	open := func(data []byte) *source {
		src := &source{bytes.NewReader(data)}
		sources = append(sources, src)
		return src
	}
	original := open(data)
	first := sizes[1]["/MediaBox"]
	resized := map[[2]float64]*source{{first["w"], first["h"]}: original}
	for p := 1; p <= len(sizes); p++ {
		size := sizes[p]["/MediaBox"]
		format := [2]float64{size["w"], size["h"]}
		from, ok := resized[format]
		if !ok {
			from = original
			if copied, ok := withPageBox(data, first, size); ok {
				from = open(copied)
			}
			resized[format] = from
		}
		tpl := importer.ImportPageFromStream(doc, &from.reader, p, "/MediaBox")
		w, h := size["w"]*25.4/72, size["h"]*25.4/72
		orientation := "P"
		if w > h {
			orientation = "L"
		}
		doc.AddPageFormat(orientation, fpdf.SizeType{Wd: min(w, h), Ht: max(w, h)})
		importer.UseImportedTemplate(doc, tpl, 0, 0, w, h)
	}
	return sources
}

// withPageBox gives every page of the PDF that has the box from the box to
// instead. The importer cuts all pages to the box of the first one, so a page
// of another format is read from such a copy. It only knows the way our own
// PDFs write a box and reports false when there is nothing to replace.
func withPageBox(data []byte, from, to map[string]float64) ([]byte, bool) {
	box := func(size map[string]float64) []byte {
		return fmt.Appendf(nil, "/MediaBox [0 0 %.2f %.2f]", size["w"], size["h"])
	}
	old, wanted := box(from), box(to)
	// The PDF finds its objects by offset, so the length must stay.
	if len(wanted) > len(old) || !bytes.Contains(data, old) {
		return nil, false
	}
	wanted = append(wanted, bytes.Repeat([]byte(" "), len(old)-len(wanted))...)
	return bytes.ReplaceAll(data, old, wanted), true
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
