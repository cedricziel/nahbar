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
)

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
	var contents [][][][]byte
	for _, m := range stream.FindAllSubmatch(doc, -1) {
		content := m[1]
		if zr, err := zlib.NewReader(bytes.NewReader(content)); err == nil {
			if plain, err := io.ReadAll(zr); err == nil {
				content = plain
			}
		}
		if shown := place.FindAllSubmatch(content, -1); len(shown) > 0 {
			contents = append(contents, shown)
		}
	}
	var items []Item
	for page, shown := range contents {
		var width, height float64
		if page < len(sizes) {
			width, height = sizes[page][0], sizes[page][1]
		}
		for _, s := range shown {
			raw := []byte(unquote.Replace(string(s[3])))
			units := make([]uint16, 0, len(raw)/2)
			for i := 0; i+1 < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
			x, _ := strconv.ParseFloat(string(s[1]), 64)
			y, _ := strconv.ParseFloat(string(s[2]), 64)
			items = append(items, Item{
				Page: page + 1, X: x * mm, Y: height - y*mm, Text: string(utf16.Decode(units)),
				PageWidth: width, PageHeight: height,
			})
		}
	}
	return items
}
