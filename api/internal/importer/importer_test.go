package importer

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "imports", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}

func date(t *testing.T, raw string) value.LocalDate {
	t.Helper()
	d, err := value.ParseLocalDate(raw)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}
	return d
}

func TestParseCSVLocaleIndonesiaAndPreview(t *testing.T) {
	t.Parallel()
	parsed, err := Parse("mandiri.csv", fixture(t, "mandiri_id.csv"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(parsed.Columns) != 3 || parsed.Columns[0] != "Tanggal" || len(parsed.Rows) != 3 {
		t.Fatalf("unexpected parsed: %+v", parsed)
	}
	mapping := Mapping{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountColumn: "Nominal", AmountMode: AmountModeSingle, DateFormat: DateFormatDDMMYYYY, NumberFormat: NumberFormatID}
	budgetID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	summary, err := PreviewWithColumns(parsed.Columns, parsed.Rows, mapping, budgetID, date(t, "2026-12-01"), date(t, "2026-12-31"), map[string]struct{}{})
	if err != nil {
		t.Fatalf("PreviewWithColumns: %v", err)
	}
	if summary.ValidCount != 2 || summary.IgnoredCount != 1 || summary.ErrorCount != 0 {
		t.Fatalf("summary counts mismatch: %+v", summary)
	}
	if summary.Rows[0].Amount != 25_000 || summary.Rows[0].Status != StatusValid {
		t.Fatalf("row 0 mismatch: %+v", summary.Rows[0])
	}
	if summary.Rows[1].Status != StatusIgnored || summary.Rows[2].Amount != 150_000 {
		t.Fatalf("ignored/third row mismatch: %+v / %+v", summary.Rows[1], summary.Rows[2])
	}
}

func TestParseDebitCreditEnglish(t *testing.T) {
	t.Parallel()
	parsed, err := Parse("bca.csv", fixture(t, "bca_en.csv"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	mapping := Mapping{
		DateColumn: "Date", DescriptionColumn: "Description", AmountMode: AmountModeDebitCredit,
		DebitColumn: "Debit", CreditColumn: "Credit", DateFormat: DateFormatYYYYMMDD, NumberFormat: NumberFormatEN,
	}
	summary, err := PreviewWithColumns(parsed.Columns, parsed.Rows, mapping, uuid.New(), date(t, "2026-12-01"), date(t, "2026-12-31"), map[string]struct{}{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if summary.ValidCount != 1 || summary.IgnoredCount != 1 || summary.Rows[0].Amount != 25_000 || summary.Rows[0].Description != "MAKAN SIANG" {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

func TestRowErrorsAndWindow1252(t *testing.T) {
	t.Parallel()
	parsed, err := Parse("errors.csv", fixture(t, "errors.csv"))
	if err != nil {
		t.Fatalf("Parse errors.csv: %v", err)
	}
	mapping := Mapping{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountColumn: "Nominal", DateFormat: DateFormatDDMMYYYY, NumberFormat: NumberFormatID}
	summary, err := PreviewWithColumns(parsed.Columns, parsed.Rows, mapping, uuid.New(), date(t, "2026-12-01"), date(t, "2026-12-31"), map[string]struct{}{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if summary.ErrorCount != 3 {
		t.Fatalf("errorCount = %d, rows=%+v", summary.ErrorCount, summary.Rows)
	}
	codes := []string{summary.Rows[0].ErrorCode, summary.Rows[1].ErrorCode, summary.Rows[2].ErrorCode}
	if codes[0] != "INVALID_DATE" || codes[1] != "AMOUNT_NOT_INTEGER" || codes[2] != "DATE_OUTSIDE_PERIOD" {
		t.Fatalf("unexpected error codes: %v", codes)
	}

	win, err := Parse("win.csv", fixture(t, "win1252.csv"))
	if err != nil {
		t.Fatalf("Parse win1252: %v", err)
	}
	if !strings.Contains(win.Rows[0].Cells[1], "Café") {
		t.Fatalf("windows-1252 not decoded: %q", win.Rows[0].Cells[1])
	}
}

func TestParseXLSXAndUnsupportedFiles(t *testing.T) {
	t.Parallel()
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	sheet := file.GetSheetName(0)
	rows := [][]any{
		{"Tanggal", "Keterangan", "Nominal"},
		{"21/12/2026", "Makan", -25000},
		{"22/12/2026", "Gaji", 5000000},
	}
	for r, row := range rows {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			if err := file.SetCellValue(sheet, cell, val); err != nil {
				t.Fatal(err)
			}
		}
	}
	buf, err := file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse("mutasi.XLSX", buf.Bytes())
	if err != nil {
		t.Fatalf("Parse xlsx: %v", err)
	}
	if len(parsed.Columns) != 3 || len(parsed.Rows) != 2 {
		t.Fatalf("unexpected xlsx parse: %+v", parsed)
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"file.pdf", fixture(t, "invalid.pdf")},
		{"rusak.xlsx", []byte("not a zip")},
		{"kosong.csv", []byte{}},
	} {
		if _, err := Parse(tc.name, tc.data); err == nil {
			t.Fatalf("%s should be rejected", tc.name)
		}
	}
	if _, err := Parse("header.csv", []byte("A;A\n1;2\n")); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("duplicate header err = %v", err)
	}
	if _, err := Parse("bom.csv", []byte("\xef\xbb\xbf\xef\xbb\xbfNama;Nilai\nA;1\n")); err != nil {
		t.Fatalf("bom header: %v", err)
	}
}

func TestRowsLimitAndNoPanic(t *testing.T) {
	t.Parallel()
	var builder bytes.Buffer
	builder.WriteString("A,B\n")
	for i := 0; i < MaxRows+1; i++ {
		builder.WriteString("x,y\n")
	}
	if _, err := Parse("banyak.csv", builder.Bytes()); !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("too many rows err = %v", err)
	}
	for _, sample := range [][]byte{
		{0xff, 0xfe, 0x00},
		[]byte("a,\"unterminated\n1,2"),
		[]byte("\n\n\n"),
		[]byte(";,\t\n;;;\n"),
	} {
		_, _ = Parse("fuzz.csv", sample)
		_, _ = Parse("fuzz.xlsx", sample)
	}
}

func TestFingerprintDedupeAndOrdinals(t *testing.T) {
	t.Parallel()
	budgetID := uuid.New()
	rows := []RawRow{
		{Number: 1, Cells: []string{"21/12/2026", "Kopi", "-15000"}},
		{Number: 2, Cells: []string{"21/12/2026", "Kopi", "-15000"}},
		{Number: 3, Cells: []string{"21/12/2026", "Kopi", "-15000"}},
	}
	mapping := Mapping{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountColumn: "Nominal"}
	columns := []string{"Tanggal", "Keterangan", "Nominal"}
	first, err := PreviewWithColumns(columns, rows, mapping, budgetID, date(t, "2026-12-01"), date(t, "2026-12-31"), map[string]struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if first.ValidCount != 3 {
		t.Fatalf("identical rows in one file should be valid: %+v", first)
	}
	if first.Rows[0].Fingerprint == first.Rows[1].Fingerprint || first.Rows[1].Fingerprint == first.Rows[2].Fingerprint {
		t.Fatalf("ordinal fingerprints must differ: %+v", first.Rows)
	}
	existing := map[string]struct{}{first.Rows[0].Fingerprint: {}}
	second, err := PreviewWithColumns(columns, rows, mapping, budgetID, date(t, "2026-12-01"), date(t, "2026-12-31"), existing)
	if err != nil {
		t.Fatal(err)
	}
	if second.DuplicateCount != 1 || second.ValidCount != 2 || second.Rows[0].Status != StatusDuplicate || second.Rows[1].Status != StatusValid {
		t.Fatalf("prefix duplicate mismatch: %+v", second)
	}
	otherBudget, _ := PreviewWithColumns(columns, rows, mapping, uuid.New(), date(t, "2026-12-01"), date(t, "2026-12-31"), existing)
	if otherBudget.DuplicateCount != 0 || otherBudget.ValidCount != 3 {
		t.Fatalf("different budget must not duplicate: %+v", otherBudget)
	}
}

func TestMappingValidationAndDates(t *testing.T) {
	t.Parallel()
	columns := []string{"Tanggal", "Keterangan", "Nominal"}
	bad := []Mapping{
		{DateColumn: "TidakAda", DescriptionColumn: "Keterangan", AmountColumn: "Nominal"},
		{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountMode: AmountModeSingle},
		{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountColumn: "Nominal", DateFormat: "XX"},
		{DateColumn: "Tanggal", DescriptionColumn: "Keterangan", AmountColumn: "Nominal", NumberFormat: "fr"},
	}
	for i, m := range bad {
		if err := m.Normalize().Validate(columns); err == nil {
			t.Fatalf("bad mapping %d should fail", i)
		}
	}
	for raw, format := range map[string]string{
		"31/02/2026": DateFormatDDMMYYYY,
		"2026-02-29": DateFormatYYYYMMDD,
		"13/13/2026": DateFormatMMDDYYYY,
	} {
		if _, err := parseImportDate(raw, format); err == nil {
			t.Fatalf("date %s (%s) should be invalid", raw, format)
		}
	}
	if parsed, err := parseImportDate("29/02/2024", DateFormatDDMMYYYY); err != nil || parsed.String() != "2024-02-29" {
		t.Fatalf("leap date failed: %v %v", parsed, err)
	}
	_ = time.RFC3339
}
