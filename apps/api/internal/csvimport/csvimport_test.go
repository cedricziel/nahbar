package csvimport

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// Excel on a German Windows writes semicolon-separated Windows-1252 files
// without a BOM; that is the file the first import test uses.
func TestReadExcelWindows1252Semicolon(t *testing.T) {
	text := "Nachname;Vorname;Geb.-Datum;Straße;PLZ;Ort;Bemerkung\r\n" +
		"Müller;Jürgen;01.02.1940;Hauptstraße 1;40217;Düsseldorf;Größe 1,65 m\r\n" +
		"Schäfer;Ute;12.11.1955;Am Bach 7;50667;Köln;\r\n"
	data, err := charmap.Windows1252.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	table, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if table.Input != "windows-1252" || table.Delimiter != ';' {
		t.Fatalf("read %q with %q, want windows-1252 and semicolon", table.Input, table.Delimiter)
	}
	if len(table.Columns) != 7 || table.Columns[3] != "Straße" {
		t.Fatalf("columns = %v", table.Columns)
	}
	if len(table.Rows) != 2 || table.Rows[0][0] != "Müller" || table.Rows[1][6] != "" {
		t.Fatalf("rows = %v", table.Rows)
	}
	if birth, err := Date(table.Rows[0][2]); err != nil || birth.Format(time.DateOnly) != "1940-02-01" {
		t.Fatalf("date %q = %v, %v", table.Rows[0][2], birth, err)
	}
	if weight, err := Number("1,65"); err != nil || weight != 1.65 {
		t.Fatalf("number = %v, %v", weight, err)
	}
}

func TestReadUTF8BOMComma(t *testing.T) {
	text := "FirstName,LastName,WeeklyHours\nAnna,Becker,\"20,5\"\n"
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte(text)...)
	table, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	if table.Input != "utf-8-bom" || table.Delimiter != ',' {
		t.Fatalf("read %q with %q, want utf-8-bom and comma", table.Input, table.Delimiter)
	}
	if table.Columns[0] != "FirstName" || table.Rows[0][2] != "20,5" {
		t.Fatalf("table = %+v", table)
	}
	if hours, err := Number(table.Rows[0][2]); err != nil || hours != 20.5 {
		t.Fatalf("hours = %v, %v", hours, err)
	}
}

func TestReadQuotedHeaderAndMultiLineFields(t *testing.T) {
	table, err := Read([]byte("\"Name, voll\";Notiz\n\"Meier, Anna\";\"Zeile 1\nZeile 2\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if table.Delimiter != ';' || table.Columns[0] != "Name, voll" {
		t.Fatalf("table = %+v", table)
	}
	if table.Rows[0][1] != "Zeile 1\nZeile 2" {
		t.Fatalf("multi-line cell = %q", table.Rows[0][1])
	}
}

func TestReadLimits(t *testing.T) {
	if _, err := Read(bytes.Repeat([]byte("a"), MaxBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized file: %v, want ErrTooLarge", err)
	}
	var file strings.Builder
	file.WriteString("A;B\n")
	for range MaxRows + 1 {
		file.WriteString("x;y\n")
	}
	if _, err := Read([]byte(file.String())); !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("too many rows: %v, want ErrTooManyRows", err)
	}
	file.Reset()
	file.WriteString("A;B\n")
	for range MaxRows {
		file.WriteString("x;y\n")
	}
	if _, err := Read([]byte(file.String())); err != nil {
		t.Fatalf("exactly %d rows: %v", MaxRows, err)
	}
}

func TestReadRejectsBrokenFiles(t *testing.T) {
	for name, data := range map[string]string{
		"no header":       "",
		"no delimiter":    "Name\nMeier\n",
		"empty column":    "Name;;Ort\nMeier;Anna;Köln\n",
		"duplicate label": "Name;name\nMeier;Anna\n",
		"too many cells":  "Name;Ort\nMeier;Anna;Köln\n",
	} {
		if _, err := Read([]byte(data)); err == nil {
			t.Errorf("%s: read %q without error", name, data)
		}
	}
}

func TestGermanParsers(t *testing.T) {
	for _, value := range []string{"01.02.1940", "1.2.1940", "1940-02-01"} {
		if got, err := Date(value); err != nil || got.Format(time.DateOnly) != "1940-02-01" {
			t.Errorf("Date(%q) = %v, %v", value, got, err)
		}
	}
	for _, value := range []string{"31.02.1940", "2026-13-01", "gestern"} {
		if _, err := Date(value); err == nil {
			t.Errorf("Date(%q) accepted", value)
		}
	}
	for value, want := range map[string]float64{"1.234,56": 1234.56, "20,5": 20.5, "20": 20, "0,25": 0.25} {
		if got, err := Number(value); err != nil || got != want {
			t.Errorf("Number(%q) = %v, %v, want %v", value, got, err, want)
		}
	}
	for _, value := range []string{"1,2,3", "viele", ""} {
		if _, err := Number(value); err == nil {
			t.Errorf("Number(%q) accepted", value)
		}
	}
	for value, want := range map[string]int{"1": 1, "Mo": 1, "Montag": 1, "Sonntag": 7, "7": 7} {
		if got, err := Weekday(value); err != nil || got != want {
			t.Errorf("Weekday(%q) = %d, %v, want %d", value, got, err, want)
		}
	}
	if _, err := Weekday("8"); err == nil {
		t.Error("Weekday(8) accepted")
	}
	for value, want := range map[string]string{"8:00": "08:00", "08:05": "08:05", "17.30": "17:30"} {
		if got, err := Clock(value); err != nil || got != want {
			t.Errorf("Clock(%q) = %q, %v, want %q", value, got, err, want)
		}
	}
	for _, value := range []string{"24:00", "8", "8:60"} {
		if _, err := Clock(value); err == nil {
			t.Errorf("Clock(%q) accepted", value)
		}
	}
}

// Matthias will most likely upload the .xlsx he has; the importer reads CSV
// only and must say so instead of reporting a column count of the zip bytes.
func TestReadRefusesExcelWorkbooks(t *testing.T) {
	for name, data := range map[string][]byte{
		"xlsx": append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0, 1, 2, ';'}, 64)...),
		"xls":  append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, bytes.Repeat([]byte{0, 1, 2, ';'}, 64)...),
	} {
		_, err := Read(data)
		if !errors.Is(err, ErrExcelWorkbook) {
			t.Errorf("%s: err = %v, want ErrExcelWorkbook", name, err)
		}
	}
	if !strings.Contains(ErrExcelWorkbook.Error(), "CSV") {
		t.Errorf("message %q does not name CSV as the way out", ErrExcelWorkbook)
	}
}
