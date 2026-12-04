package pdf

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"
)

var (
	pdfStream  = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)
	pdfShow    = regexp.MustCompile(`(?s)\(((?:\\.|[^\\)])*)\)\s*Tj`)
	pdfUnquote = strings.NewReplacer(`\\`, `\`, `\(`, `(`, `\)`, `)`, `\r`, "\r")
)

// pdfText returns the text the document shows, one line per Tj operator.
// fpdf writes UTF-8 font text as UTF-16BE inside literal strings.
func pdfText(t *testing.T, doc []byte) string {
	t.Helper()
	var lines []string
	for _, m := range pdfStream.FindAllSubmatch(doc, -1) {
		content := m[1]
		if zr, err := zlib.NewReader(bytes.NewReader(content)); err == nil {
			if plain, err := io.ReadAll(zr); err == nil {
				content = plain
			}
		}
		for _, s := range pdfShow.FindAllSubmatch(content, -1) {
			raw := []byte(pdfUnquote.Replace(string(s[1])))
			if len(raw)%2 != 0 {
				t.Fatalf("odd UTF-16 string %q", raw)
			}
			units := make([]uint16, 0, len(raw)/2)
			for i := 0; i < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
			lines = append(lines, string(utf16.Decode(units)))
		}
	}
	return strings.Join(lines, "\n")
}
