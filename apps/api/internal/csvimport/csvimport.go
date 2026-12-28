// Package csvimport reads the CSV files the import wizard accepts: a header
// row, semicolon or comma, UTF-8 (with or without BOM) or Windows-1252, German
// dates and decimal commas. It holds no database code so its rules are cheap
// to test on their own.
package csvimport

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

const (
	// MaxBytes is the largest file the import accepts.
	MaxBytes = 5 << 20
	// MaxRows is the largest number of data rows behind the header.
	MaxRows = 5000
)

var (
	ErrTooLarge    = errors.New("die Datei ist größer als 5 MB")
	ErrTooManyRows = errors.New("die Datei hat mehr als 5.000 Zeilen")
	ErrNoHeader    = errors.New("die Datei hat keine Kopfzeile")
	ErrNoDelimiter = errors.New("das Trennzeichen ist weder Semikolon noch Komma")
	// ErrExcelWorkbook is the answer to a legacy .xls upload.
	ErrExcelWorkbook = errors.New("Das alte Excel-Format (.xls) kann der Import nicht lesen. Bitte in Excel über „Speichern unter“ als „Excel-Arbeitsmappe (.xlsx)“ oder als „CSV UTF-8 (durch Trennzeichen getrennt)“ speichern und diese Datei hochladen")
)

// Table is a decoded CSV file.
type Table struct {
	Columns   []string
	Rows      [][]string
	Delimiter rune
	Input     string // "utf-8", "utf-8-bom", "windows-1252" or "xlsx"
	// Sheets and Sheet are set for a workbook: the visible sheets in file
	// order and the one that was read.
	Sheets []string
	Sheet  string
}

// Read decodes data and splits it into a header and its rows. The encoding is
// UTF-8 when it is valid UTF-8 (a leading BOM is removed), Windows-1252
// otherwise. The delimiter is the one that occurs more often in the header.
func Read(data []byte) (*Table, error) { return ReadSheet(data, "") }

// ReadSheet is Read for a file that may be an .xlsx workbook; sheet names the
// worksheet to read and defaults to the first visible one. A CSV has no sheets
// and ignores it.
func ReadSheet(data []byte, sheet string) (*Table, error) {
	if len(data) > MaxBytes {
		return nil, ErrTooLarge
	}
	if bytes.HasPrefix(data, legacyExcelMagic) {
		return nil, ErrExcelWorkbook
	}
	if bytes.HasPrefix(data, zipMagic) {
		return readWorkbook(data, sheet)
	}
	text, encoding, err := decode(data)
	if err != nil {
		return nil, err
	}
	delimiter, err := detectDelimiter(text)
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("die Datei ist kein gültiges CSV: %w", err)
	}
	table, err := tableFrom(records)
	if err != nil {
		return nil, err
	}
	table.Delimiter, table.Input = delimiter, encoding
	return table, nil
}

// tableFrom turns the records of a file, header first, into a Table.
func tableFrom(records [][]string) (*Table, error) {
	if len(records) == 0 {
		return nil, ErrNoHeader
	}
	columns := make([]string, len(records[0]))
	seen := map[string]bool{}
	for i, raw := range records[0] {
		column := strings.TrimSpace(raw)
		if column == "" {
			return nil, fmt.Errorf("Spalte %d der Kopfzeile ist leer", i+1)
		}
		if seen[strings.ToLower(column)] {
			return nil, fmt.Errorf("die Spalte %q kommt mehrfach vor", column)
		}
		seen[strings.ToLower(column)] = true
		columns[i] = column
	}
	rows := make([][]string, 0, len(records)-1)
	for _, record := range records[1:] {
		if blank(record) {
			continue
		}
		if len(rows) == MaxRows {
			return nil, ErrTooManyRows
		}
		if len(record) > len(columns) {
			return nil, fmt.Errorf("Zeile %d hat mehr Spalten als die Kopfzeile", len(rows)+2)
		}
		row := make([]string, len(columns))
		for i := range row {
			if i < len(record) {
				row[i] = strings.TrimSpace(record[i])
			}
		}
		rows = append(rows, row)
	}
	return &Table{Columns: columns, Rows: rows}, nil
}

var (
	// zipMagic starts an .xlsx; legacyExcelMagic starts the compound file of an .xls.
	zipMagic         = []byte("PK\x03\x04")
	legacyExcelMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
)

func blank(record []string) bool {
	for _, value := range record {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}

func decode(data []byte) (string, string, error) {
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		data = data[3:]
		if !isUTF8(data) {
			return "", "", errors.New("die Datei beginnt mit einem UTF-8-BOM, ist aber kein UTF-8")
		}
		return string(data), "utf-8-bom", nil
	}
	if isUTF8(data) {
		return string(data), "utf-8", nil
	}
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(data)
	if err != nil {
		return "", "", fmt.Errorf("die Kodierung der Datei ist unbekannt: %w", err)
	}
	return string(decoded), "windows-1252", nil
}

func isUTF8(data []byte) bool { return utf8.Valid(data) }

// detectDelimiter picks the delimiter of the header line, ignoring separators
// inside quoted headers.
func detectDelimiter(text string) (rune, error) {
	line, _, _ := strings.Cut(text, "\n")
	line = strings.TrimSuffix(line, "\r")
	var quoted bool
	var semicolons, commas int
	for _, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
		case quoted:
		case r == ';':
			semicolons++
		case r == ',':
			commas++
		}
	}
	switch {
	case semicolons == 0 && commas == 0:
		return 0, ErrNoDelimiter
	case semicolons >= commas:
		return ';', nil
	default:
		return ',', nil
	}
}

// Date parses a German date (TT.MM.JJJJ or T.M.JJJJ) and an ISO date
// (JJJJ-MM-TT), returning the day in the local time zone.
func Date(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{"02.01.2006", "2.1.2006", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("%q ist kein Datum (erwartet TT.MM.JJJJ)", value)
}

// Number parses a German decimal number ("1.234,56", "20,5", "20").
func Number(value string) (float64, error) {
	text := strings.TrimSpace(strings.ReplaceAll(value, "\u00a0", ""))
	if text == "" {
		return 0, errors.New("keine Zahl")
	}
	if strings.Count(text, ",") > 1 {
		return 0, fmt.Errorf("%q ist keine Zahl", value)
	}
	text = strings.ReplaceAll(text, ".", "")
	text = strings.ReplaceAll(text, ",", ".")
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q ist keine Zahl", value)
	}
	return number, nil
}

var weekdayNames = map[string]int{
	"mo": 1, "montag": 1,
	"di": 2, "dienstag": 2,
	"mi": 3, "mittwoch": 3,
	"do": 4, "donnerstag": 4,
	"fr": 5, "freitag": 5,
	"sa": 6, "samstag": 6, "sonnabend": 6,
	"so": 7, "sonntag": 7,
}

// Weekday parses 1–7 or a German weekday name into the ISO weekday.
func Weekday(value string) (int, error) {
	text := strings.ToLower(strings.TrimSpace(value))
	if n, err := strconv.Atoi(text); err == nil && n >= 1 && n <= 7 {
		return n, nil
	}
	if n, ok := weekdayNames[text]; ok {
		return n, nil
	}
	return 0, fmt.Errorf("%q ist kein Wochentag", value)
}

// Clock parses a time ("8:00", "08:00") into HH:MM.
func Clock(value string) (string, error) {
	text := strings.TrimSpace(value)
	parts := strings.FieldsFunc(text, func(r rune) bool { return r == ':' || r == '.' })
	if len(parts) != 2 {
		return "", fmt.Errorf("%q ist keine Uhrzeit (erwartet HH:MM)", value)
	}
	hour, err1 := strconv.Atoi(parts[0])
	minute, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return "", fmt.Errorf("%q ist keine Uhrzeit (erwartet HH:MM)", value)
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}

// euroPattern is a German amount: digits with optional thousands dots and up
// to two decimals after the comma. "15.60" is no amount: a dot always groups
// three digits.
var euroPattern = regexp.MustCompile(`^(\d{1,3}(\.\d{3})+|\d+)(,\d{1,2})?$`)

// Euro parses a German amount in euros ("15,00", "1.690,00", "15,00 €", "15")
// into cents. It refuses zero, negative amounts and more than two decimals.
func Euro(value string) (int, error) {
	cents, err := EuroOrZero(value)
	if err == nil && cents == 0 {
		return 0, fmt.Errorf("%q ist kein Betrag über null", value)
	}
	return cents, err
}

// EuroOrZero is Euro for amounts that may be 0,00.
func EuroOrZero(value string) (int, error) {
	text := strings.NewReplacer(" ", "", " ", "", "€", "", "EUR", "", "eur", "").Replace(value)
	if !euroPattern.MatchString(text) {
		return 0, fmt.Errorf("%q ist kein Betrag", value)
	}
	whole, fraction, _ := strings.Cut(strings.ReplaceAll(text, ".", ""), ",")
	euros, err := strconv.Atoi(whole)
	if err != nil {
		return 0, fmt.Errorf("%q ist kein Betrag", value)
	}
	cents := 0
	if fraction != "" {
		if cents, err = strconv.Atoi((fraction + "0")[:2]); err != nil {
			return 0, fmt.Errorf("%q ist kein Betrag", value)
		}
	}
	return euros*100 + cents, nil
}
