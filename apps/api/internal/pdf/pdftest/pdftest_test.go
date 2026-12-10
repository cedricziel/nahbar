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

func TestPlacedGivesPageAndPosition(t *testing.T) {
	const content = "BT 28.35 595.28 Td (\x00H\x00i) Tj ET\n"
	doc := []byte("%PDF-1.4\n1 0 obj\n<</Type /Pages\n/MediaBox [0 0 841.89 595.28]\n>>\nendobj\n" +
		"3 0 obj\n<</Type /Page\n/Parent 1 0 R>>\nendobj\n" +
		"4 0 obj\n<<>>\nstream\n" + content + "\nendstream\nendobj\n")
	items := Placed(doc)
	if len(items) != 1 {
		t.Fatalf("%d items, want 1", len(items))
	}
	got := items[0]
	if got.Text != "Hi" || got.Page != 1 || got.PageWidth < 296 || got.PageHeight < 209 || got.X < 9.9 || got.X > 10.1 || got.Y > 0.01 {
		t.Errorf("item %+v", got)
	}
}
