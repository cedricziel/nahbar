package csvimport

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	// maxUnzipBytes and maxSheetXMLBytes cap what a workbook may expand to, so
	// a small zip cannot exhaust memory. A 5,000-row sheet is far below both.
	maxUnzipBytes    = 64 << 20
	maxSheetXMLBytes = 24 << 20
	// maxScannedRows bounds the rows read from a sheet, blank or not: Excel
	// files often carry formatted empty rows down to the last one.
	maxScannedRows = 100_000
	maxColumns     = 200
)

var (
	ErrNotWorkbook = errors.New("die Datei ist keine gültige Excel-Arbeitsmappe (.xlsx)")
	ErrNoSheets    = errors.New("die Arbeitsmappe enthält kein sichtbares Blatt")
	ErrTooWide     = errors.New("das Blatt hat mehr als 200 Spalten")
)

// readWorkbook reads one worksheet of an .xlsx as a Table. Cells keep their
// meaning: dates become TT.MM.JJJJ (a time of day HH:MM), numbers lose float
// noise and use the decimal comma the CSV path expects, text stays text and an
// empty cell stays empty.
func readWorkbook(data []byte, sheet string) (*Table, error) {
	file, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{
		UnzipSizeLimit:    maxUnzipBytes,
		UnzipXMLSizeLimit: maxSheetXMLBytes,
	})
	if err != nil {
		return nil, ErrNotWorkbook
	}
	defer file.Close()

	var sheets []string
	for _, name := range file.GetSheetList() {
		if visible, err := file.GetSheetVisible(name); err == nil && visible {
			sheets = append(sheets, name)
		}
	}
	if len(sheets) == 0 {
		return nil, ErrNoSheets
	}
	if sheet == "" {
		sheet = sheets[0]
	}
	if !contains(sheets, sheet) {
		return nil, fmt.Errorf("das Blatt %q gibt es in der Arbeitsmappe nicht", sheet)
	}
	rows, err := file.Rows(sheet)
	if err != nil {
		return nil, ErrNotWorkbook
	}
	defer rows.Close()

	var records [][]string
	dataRows := 0
	for scanned := 0; rows.Next(); scanned++ {
		if scanned >= maxScannedRows {
			return nil, ErrTooManyRows
		}
		cells, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, ErrNotWorkbook
		}
		if len(cells) > maxColumns {
			return nil, ErrTooWide
		}
		record, err := typedRow(file, sheet, scanned+1, cells)
		if err != nil {
			return nil, err
		}
		if len(records) > 0 && !blank(record) {
			if dataRows == MaxRows {
				return nil, ErrTooManyRows
			}
			dataRows++
		}
		if len(records) == 0 && blank(record) {
			continue // the header is the first non-blank row
		}
		records = append(records, record)
	}
	if len(records) > 0 {
		records[0] = trimTrailingEmpty(records[0])
	}
	table, err := tableFrom(records)
	if err != nil {
		return nil, err
	}
	table.Input, table.Sheets, table.Sheet = "xlsx", sheets, sheet
	return table, nil
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func trimTrailingEmpty(header []string) []string {
	for len(header) > 0 && strings.TrimSpace(header[len(header)-1]) == "" {
		header = header[:len(header)-1]
	}
	return header
}

// typedRow converts the raw cells of one row by their cell type and number
// format. Raw values are the stored ones: serial dates and unformatted numbers.
func typedRow(file *excelize.File, sheet string, rowNumber int, raw []string) ([]string, error) {
	out := make([]string, len(raw))
	for i, value := range raw {
		if value == "" {
			continue
		}
		cell, err := excelize.CoordinatesToCellName(i+1, rowNumber)
		if err != nil {
			return nil, ErrNotWorkbook
		}
		kind, err := file.GetCellType(sheet, cell)
		if err != nil {
			return nil, ErrNotWorkbook
		}
		switch kind {
		case excelize.CellTypeUnset, excelize.CellTypeNumber, excelize.CellTypeDate:
			out[i] = numericCell(file, sheet, cell, value)
		case excelize.CellTypeBool:
			out[i] = map[string]string{"1": "WAHR", "0": "FALSCH"}[value]
		default:
			out[i] = value
		}
	}
	return out, nil
}

// numericCell renders a stored number: a date or time of day when the cell's
// number format is one, otherwise the number in German notation.
func numericCell(file *excelize.File, sheet, cell, raw string) string {
	serial, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(serial) || math.IsInf(serial, 0) {
		return raw
	}
	if isDateCell(file, sheet, cell) {
		moment, err := excelize.ExcelDateToTime(serial, false)
		if err == nil {
			if serial < 1 {
				return moment.Format("15:04")
			}
			return moment.Format("02.01.2006")
		}
	}
	// Excel keeps 15 significant digits; the binary float behind 14.5 may
	// print as 14.499999999999998 otherwise.
	clean := strconv.FormatFloat(serial, 'g', 15, 64)
	parsed, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return raw
	}
	return strings.Replace(strconv.FormatFloat(parsed, 'f', -1, 64), ".", ",", 1)
}

func isDateCell(file *excelize.File, sheet, cell string) bool {
	styleID, err := file.GetCellStyle(sheet, cell)
	if err != nil || styleID == 0 {
		return false
	}
	style, err := file.GetStyle(styleID)
	if err != nil || style == nil {
		return false
	}
	if style.CustomNumFmt != nil {
		return formatHasDateTokens(*style.CustomNumFmt)
	}
	return builtinDateFormat(style.NumFmt)
}

// builtinDateFormat lists the built-in number formats that show a date or time.
func builtinDateFormat(id int) bool {
	switch {
	case id >= 14 && id <= 22, id >= 45 && id <= 47:
		return true
	case id >= 27 && id <= 36, id >= 50 && id <= 58:
		return true // the locale-dependent East Asian and Thai date formats
	}
	return false
}

// formatHasDateTokens reports whether a custom format has a day, month, year,
// hour or second code outside quotes, escapes and [brackets].
func formatHasDateTokens(format string) bool {
	inQuote, inBracket := false, false
	for i := 0; i < len(format); i++ {
		switch c := format[i]; {
		case c == '"':
			inQuote = !inQuote
		case inQuote:
		case c == '\\' || c == '_' || c == '*':
			i++
		case c == '[':
			inBracket = true
		case c == ']':
			inBracket = false
		case inBracket:
		case strings.ContainsRune("dmyhsDMYHS", rune(c)):
			return true
		}
	}
	return false
}
