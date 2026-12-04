package pdftest

import (
	"bytes"
	"compress/zlib"
	"strings"
	"testing"
)

// About one compressed stream in 256 ends in 0x0D, which must not be taken for
// the CR of a CRLF before "endstream".
func TestTextReadsStreamsEndingInCarriageReturn(t *testing.T) {
	for repeat := 1; repeat < 4096; repeat++ {
		content := strings.Repeat("BT (\x00A\x00B) Tj ET\n", repeat)
		var packed bytes.Buffer
		zw := zlib.NewWriter(&packed)
		_, _ = zw.Write([]byte(content))
		_ = zw.Close()
		if packed.Bytes()[packed.Len()-1] != '\r' {
			continue
		}
		doc := append([]byte("%PDF-1.4\n1 0 obj\n<< >>\nstream\n"), packed.Bytes()...)
		doc = append(doc, "\nendstream\nendobj\n"...)
		want := strings.TrimSuffix(strings.Repeat("AB\n", repeat), "\n")
		if got := Text(doc); got != want {
			t.Fatalf("a stream ending in CR was not decoded: %d lines, want %d", strings.Count(got, "\n")+1, repeat)
		}
		return
	}
	t.Fatal("no stream ending in CR found; widen the search")
}
