// Package pdftest reads back the text of PDFs written by package pdf, for tests.
package pdftest

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strings"
	"unicode/utf16"
)

var (
	stream  = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)
	show    = regexp.MustCompile(`(?s)\(((?:\\.|[^\\)])*)\)\s*Tj`)
	unquote = strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
)

// Text returns the text the document shows, one line per Tj operator. fpdf
// writes UTF-8 font text as UTF-16BE inside literal strings.
func Text(doc []byte) string {
	var lines []string
	for _, m := range stream.FindAllSubmatch(doc, -1) {
		content := m[1]
		if zr, err := zlib.NewReader(bytes.NewReader(content)); err == nil {
			if plain, err := io.ReadAll(zr); err == nil {
				content = plain
			}
		}
		for _, s := range show.FindAllSubmatch(content, -1) {
			raw := []byte(unquote.Replace(string(s[1])))
			units := make([]uint16, 0, len(raw)/2)
			for i := 0; i+1 < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
			lines = append(lines, string(utf16.Decode(units)))
		}
	}
	return strings.Join(lines, "\n")
}
