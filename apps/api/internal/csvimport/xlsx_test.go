package csvimport

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func workbook(t *testing.T, build func(f *excelize.File)) []byte {
	t.Helper()
	f := excelize.NewFile()
	build(f)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestReadWorkbookKeepsCellMeaning(t *testing.T) {
	data := workbook(t, func(f *excelize.File) {
		const sheet = "Sheet1"
		date, _ := f.NewStyle(&excelize.Style{NumFmt: 14})
		custom := "dd.mm.yyyy"
		german, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &custom})
		clock := "hh:mm"
		timeStyle, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &clock})
		quoted := `0 "d"`
		plain, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &quoted})
		for i, h := range []string{"Text", "Datum", "Datum2", "Zahl", "Rauschen", "Ganzzahl", "Leer", "Uhrzeit", "Tage", "Ende"} {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			must(t, f.SetCellValue(sheet, cell, h))
		}
		must(t, f.SetCellValue(sheet, "A2", "Thomasstraße 18"))
		must(t, f.SetCellInt(sheet, "B2", 15779)) // 14.03.1943
		must(t, f.SetCellInt(sheet, "C2", 15779))
		must(t, f.SetCellFloat(sheet, "D2", 14.5, -1, 64))
		must(t, f.SetCellFloat(sheet, "E2", 0.1+0.2, -1, 64))
		must(t, f.SetCellInt(sheet, "F2", 1690))
		must(t, f.SetCellFloat(sheet, "H2", 0.3333333333333333, -1, 64))
		must(t, f.SetCellInt(sheet, "I2", 30))
		must(t, f.SetCellValue(sheet, "J2", "x"))
		must(t, f.SetCellStyle(sheet, "B2", "B2", date))
		must(t, f.SetCellStyle(sheet, "C2", "C2", german))
		must(t, f.SetCellStyle(sheet, "H2", "H2", timeStyle))
		must(t, f.SetCellStyle(sheet, "I2", "I2", plain))
	})
	table, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if table.Input != "xlsx" || table.Sheet != "Sheet1" || !slices.Equal(table.Sheets, []string{"Sheet1"}) {
		t.Fatalf("input %q sheet %q sheets %v", table.Input, table.Sheet, table.Sheets)
	}
	want := []string{"Thomasstraße 18", "14.03.1943", "14.03.1943", "14,5", "0,3", "1690", "", "08:00", "30", "x"}
	if !slices.Equal(table.Rows[0], want) {
		t.Fatalf("row = %q, want %q", table.Rows[0], want)
	}
	// The values go through the same parsers the CSV path uses.
	if n, err := Number(table.Rows[0][3]); err != nil || n != 14.5 {
		t.Fatalf("number = %v, %v", n, err)
	}
	if d, err := Date(table.Rows[0][1]); err != nil || d.Format(time.DateOnly) != "1943-03-14" {
		t.Fatalf("date = %v, %v", d, err)
	}
	if c, err := Clock(table.Rows[0][7]); err != nil || c != "08:00" {
		t.Fatalf("clock = %v, %v", c, err)
	}
}

func TestReadWorkbookSheets(t *testing.T) {
	data := workbook(t, func(f *excelize.File) {
		_, err := f.NewSheet("Mitarbeiterinnen")
		must(t, err)
		_, err = f.NewSheet("Geheim")
		must(t, err)
		_, err = f.NewSheet("Hinweise")
		must(t, err)
		must(t, f.SetSheetVisible("Geheim", false))
		must(t, f.SetSheetRow("Sheet1", "A1", &[]string{"Vorname", "Nachname"}))
		must(t, f.SetSheetRow("Sheet1", "A3", &[]string{"Helga", "Schneider"})) // a blank row between
		must(t, f.SetSheetRow("Mitarbeiterinnen", "A2", &[]string{"Name", "E-Mail", "", ""}))
		must(t, f.SetSheetRow("Mitarbeiterinnen", "A3", &[]string{"Sandra", "s@example.com"}))
		must(t, f.SetSheetRow("Hinweise", "A1", &[]string{"Thema", ""}))
	})
	first, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Sheets, []string{"Sheet1", "Mitarbeiterinnen", "Hinweise"}) || first.Sheet != "Sheet1" {
		t.Fatalf("sheets %v, read %q (hidden sheets must not be offered)", first.Sheets, first.Sheet)
	}
	if !slices.Equal(first.Columns, []string{"Vorname", "Nachname"}) || len(first.Rows) != 1 || first.Rows[0][0] != "Helga" {
		t.Fatalf("first sheet = %v %v", first.Columns, first.Rows)
	}
	second, err := ReadSheet(data, "Mitarbeiterinnen")
	if err != nil {
		t.Fatal(err)
	}
	// A leading blank row and trailing empty header cells do not matter.
	if !slices.Equal(second.Columns, []string{"Name", "E-Mail"}) || second.Sheet != "Mitarbeiterinnen" || second.Rows[0][1] != "s@example.com" {
		t.Fatalf("second sheet = %v %v", second.Columns, second.Rows)
	}
	if _, err := ReadSheet(data, "Geheim"); err == nil {
		t.Fatal("a hidden sheet is readable")
	}
	if _, err := ReadSheet(data, "Gibt es nicht"); err == nil {
		t.Fatal("an unknown sheet is readable")
	}
}

func TestReadWorkbookCapsRows(t *testing.T) {
	build := func(rows int) []byte {
		return workbook(t, func(f *excelize.File) {
			must(t, f.SetSheetRow("Sheet1", "A1", &[]string{"Name"}))
			for i := 2; i <= rows+1; i++ {
				must(t, f.SetCellValue("Sheet1", fmt.Sprintf("A%d", i), "x"))
			}
		})
	}
	if table, err := Read(build(MaxRows)); err != nil || len(table.Rows) != MaxRows {
		t.Fatalf("%d rows: %v", MaxRows, err)
	}
	if _, err := Read(build(MaxRows + 1)); !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("err = %v, want ErrTooManyRows", err)
	}
}

func TestReadWorkbookRefusesAZipBomb(t *testing.T) {
	if _, err := Read(sheetOfRepeatedRows(t, 1)); errors.Is(err, ErrNotWorkbook) {
		t.Fatalf("the control workbook is unreadable: %v", err)
	}
	bomb := sheetOfRepeatedRows(t, 1700)
	if len(bomb) > MaxBytes {
		t.Fatalf("bomb is %d bytes, not under the upload limit", len(bomb))
	}
	if _, err := Read(bomb); !errors.Is(err, ErrNotWorkbook) {
		t.Fatalf("err = %v, a workbook that expands to 100 MB must be refused", err)
	}
}

// sheetOfRepeatedRows is a workbook whose sheet XML is chunks * 62 KB.
func sheetOfRepeatedRows(t *testing.T, chunks int) []byte {
	t.Helper()
	valid := workbook(t, func(f *excelize.File) { must(t, f.SetSheetRow("Sheet1", "A1", &[]string{"Name"})) })
	reader, err := zip.NewReader(bytes.NewReader(valid), int64(len(valid)))
	must(t, err)
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for _, entry := range reader.File {
		w, err := writer.Create(entry.Name)
		must(t, err)
		if entry.Name != "xl/worksheets/sheet1.xml" {
			r, err := entry.Open()
			must(t, err)
			_, err = io.Copy(w, r)
			must(t, err)
			r.Close()
			continue
		}
		// 100 MB of valid-looking rows deflate to a few hundred KB.
		_, err = io.WriteString(w, `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
		must(t, err)
		chunk := bytes.Repeat([]byte(`<row r="1"><c r="A1" t="inlineStr"><is><t>x</t></is></c></row>`), 1000)
		for i := 0; i < chunks; i++ {
			_, err = w.Write(chunk)
			must(t, err)
		}
		_, err = io.WriteString(w, `</sheetData></worksheet>`)
		must(t, err)
	}
	must(t, writer.Close())
	return out.Bytes()
}

func TestReadRefusesAZipThatIsNoWorkbook(t *testing.T) {
	data := append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0, 1, 2, ';'}, 64)...)
	if _, err := Read(data); !errors.Is(err, ErrNotWorkbook) {
		t.Fatalf("err = %v, want ErrNotWorkbook", err)
	}
}
