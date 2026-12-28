// Package pdftest reads back the text of PDFs written by package pdf, for tests.
package pdftest

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

var (
	stream  = regexp.MustCompile(`(?s)stream\r?\n(.*?)\nendstream`)
	unquote = strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
)

// Text returns the text the document shows, one line per Tj operator. fpdf
// writes UTF-8 font text as UTF-16BE inside literal strings.
func Text(doc []byte) string {
	var lines []string
	for _, p := range Placed(doc) {
		lines = append(lines, p.Text)
	}
	return strings.Join(lines, "\n")
}

var (
	place    = regexp.MustCompile(`(?s)(?:BT ([\d.]+) ([\d.]+) Td\s*)?\(((?:\\.|[^\\)])*)\)\s*Tj`)
	mediaBox = regexp.MustCompile(`/MediaBox \[0 0 ([\d.]+) ([\d.]+)\]`)

	pageObject  = regexp.MustCompile(`(?s)<</Type /Page\b.*?>>`)
	pagesObject = regexp.MustCompile(`(?s)<</Type /Pages\b.*?>>`)

	// A page of a bundled PDF only draws an imported page, which is an object
	// of its own.
	useImported = regexp.MustCompile(`([\d.]+) 0 0 ([\d.]+) \S+ \S+ cm (/GOFPDITPL[\d-]+) Do`)
)

// inflate returns the plain content of a stream.
func inflate(content []byte) []byte {
	if zr, err := zlib.NewReader(bytes.NewReader(content)); err == nil {
		if plain, err := io.ReadAll(zr); err == nil {
			return plain
		}
	}
	return content
}

// imported returns the content of the imported page a bundled page names.
func imported(doc, name []byte) []byte {
	ref := regexp.MustCompile(regexp.QuoteMeta(string(name)) + `\s+(\d+) 0 R`).FindSubmatch(doc)
	if ref == nil {
		return nil
	}
	start := bytes.Index(doc, []byte("\n"+string(ref[1])+" 0 obj"))
	if start < 0 {
		return nil
	}
	if m := stream.FindSubmatch(doc[start:]); m != nil {
		return inflate(m[1])
	}
	return nil
}

// Item is one piece of text with the position of its start on a page, in
// millimetres from the page's top left corner.
type Item struct {
	Page       int
	X, Y       float64
	Text       string
	PageWidth  float64
	PageHeight float64
}

// Placed returns the text of the document in drawing order, each piece with
// its page (from 1) and position, so tests can tell which cell holds it. Y is
// the text's baseline.
func Placed(doc []byte) []Item {
	const mm = 25.4 / 72
	box := func(b []byte) (size [2]float64, ok bool) {
		m := mediaBox.FindSubmatch(b)
		if m == nil {
			return size, false
		}
		w, _ := strconv.ParseFloat(string(m[1]), 64)
		h, _ := strconv.ParseFloat(string(m[2]), 64)
		return [2]float64{w * mm, h * mm}, true
	}
	// A page without a box of its own has the size of the page tree.
	fallback, _ := box(pagesObject.Find(doc))
	var sizes [][2]float64
	for _, m := range pageObject.FindAll(doc, -1) {
		size, ok := box(m)
		if !ok {
			size = fallback
		}
		sizes = append(sizes, size)
	}
	type pageContent struct {
		shown          [][][]byte
		scaleX, scaleY float64
	}
	var contents, bundled []pageContent
	for _, m := range stream.FindAllSubmatch(doc, -1) {
		content := inflate(m[1])
		if use := useImported.FindSubmatch(content); use != nil {
			page := pageContent{shown: place.FindAllSubmatch(imported(doc, use[3]), -1)}
			page.scaleX, _ = strconv.ParseFloat(string(use[1]), 64)
			page.scaleY, _ = strconv.ParseFloat(string(use[2]), 64)
			bundled = append(bundled, page)
			continue
		}
		if shown := place.FindAllSubmatch(content, -1); len(shown) > 0 {
			contents = append(contents, pageContent{shown, 1, 1})
		}
	}
	// Imported pages are objects in no particular order, so a document made of
	// them only is read page by page instead.
	if len(bundled) > 0 && len(bundled) == len(sizes) {
		contents = bundled
	}
	var items []Item
	for page, content := range contents {
		var width, height float64
		if page < len(sizes) {
			width, height = sizes[page][0], sizes[page][1]
		}
		for _, s := range content.shown {
			raw := []byte(unquote.Replace(string(s[3])))
			units := make([]uint16, 0, len(raw)/2)
			for i := 0; i+1 < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
			x, _ := strconv.ParseFloat(string(s[1]), 64)
			y, _ := strconv.ParseFloat(string(s[2]), 64)
			items = append(items, Item{
				Page: page + 1, X: x * content.scaleX * mm, Y: height - y*content.scaleY*mm, Text: string(utf16.Decode(units)),
				PageWidth: width, PageHeight: height,
			})
		}
	}
	return items
}
