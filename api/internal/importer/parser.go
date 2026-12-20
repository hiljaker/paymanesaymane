package importer

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	MaxRows    = 5000
	MaxCols    = 200
	MaxCellLen = 2000
)

var (
	ErrUnsupportedFile = errors.New("format file impor tidak didukung")
	ErrInvalidHeader   = errors.New("header file impor tidak valid")
	ErrTooManyRows     = errors.New("jumlah baris impor melebihi batas")
)

type RawRow struct {
	Number int
	Cells  []string
}

type ParsedFile struct {
	Columns []string
	Rows    []RawRow
}

// Parse membaca CSV/XLSX dari memori tanpa menulis file mentah ke disk.
func Parse(filename string, data []byte) (ParsedFile, error) {
	if len(data) == 0 {
		return ParsedFile{}, ErrUnsupportedFile
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	var rows [][]string
	var err error
	switch ext {
	case ".csv":
		rows, err = parseCSV(data)
	case ".xlsx":
		rows, err = parseXLSX(data)
	default:
		return ParsedFile{}, ErrUnsupportedFile
	}
	if err != nil {
		return ParsedFile{}, err
	}
	return buildParsedFile(rows)
}

func parseCSV(data []byte) ([][]string, error) {
	text := decodeText(data)
	delimiter := detectDelimiter(text)
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnsupportedFile, err)
	}
	return records, nil
}

func parseXLSX(data []byte) ([][]string, error) {
	file, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{
		UnzipSizeLimit:    64 << 20,
		UnzipXMLSizeLimit: 64 << 20,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnsupportedFile, err)
	}
	defer func() { _ = file.Close() }()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, ErrUnsupportedFile
	}
	rows, err := file.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnsupportedFile, err)
	}
	return rows, nil
}

func buildParsedFile(records [][]string) (ParsedFile, error) {
	nonEmpty := make([][]string, 0, len(records))
	for _, record := range records {
		trimmed := make([]string, len(record))
		empty := true
		for i, cell := range record {
			if utf8.RuneCountInString(cell) > MaxCellLen {
				cell = string([]rune(cell)[:MaxCellLen])
			}
			trimmed[i] = cell
			if strings.TrimSpace(cell) != "" {
				empty = false
			}
		}
		if !empty {
			nonEmpty = append(nonEmpty, trimmed)
		}
	}
	if len(nonEmpty) == 0 {
		return ParsedFile{}, ErrInvalidHeader
	}
	headerRow := append([]string(nil), nonEmpty[0]...)
	for i := range headerRow {
		headerRow[i] = strings.TrimPrefix(strings.TrimSpace(headerRow[i]), "\ufeff")
	}
	if len(headerRow) > MaxCols {
		return ParsedFile{}, ErrInvalidHeader
	}
	if len(nonEmpty)-1 > MaxRows {
		return ParsedFile{}, ErrTooManyRows
	}
	columns := make([]string, len(headerRow))
	seen := make(map[string]struct{}, len(headerRow))
	for i, raw := range headerRow {
		name := strings.TrimSpace(raw)
		if name == "" {
			name = fmt.Sprintf("column_%d", i+1)
		}
		if _, duplicate := seen[name]; duplicate {
			return ParsedFile{}, ErrInvalidHeader
		}
		seen[name] = struct{}{}
		columns[i] = name
	}
	rows := make([]RawRow, 0, len(nonEmpty)-1)
	for index, record := range nonEmpty[1:] {
		cells := make([]string, len(columns))
		for i := range columns {
			if i < len(record) {
				cells[i] = strings.TrimSpace(record[i])
			}
		}
		rows = append(rows, RawRow{Number: index + 1, Cells: cells})
	}
	return ParsedFile{Columns: columns, Rows: rows}, nil
}

func decodeText(data []byte) string {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(data) {
		return string(data)
	}
	var builder strings.Builder
	for _, b := range data {
		builder.WriteRune(decodeWindows1252(b))
	}
	return builder.String()
}

func decodeWindows1252(b byte) rune {
	if b < 0x80 || b >= 0xA0 {
		return rune(b)
	}
	table := [32]rune{
		0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
		0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
		0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
		0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
	}
	return table[b-0x80]
}

func detectDelimiter(text string) rune {
	firstLine := text
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		firstLine = text[:index]
	}
	candidates := []rune{';', ',', '\t'}
	best := ','
	bestCount := 0
	inQuotes := false
	counts := map[rune]int{}
	for _, ch := range firstLine {
		if ch == '"' {
			inQuotes = !inQuotes
			continue
		}
		if inQuotes {
			continue
		}
		switch ch {
		case ';', ',', '\t':
			counts[ch]++
		}
	}
	for _, candidate := range candidates {
		if counts[candidate] > bestCount {
			best = candidate
			bestCount = counts[candidate]
		}
	}
	return best
}
