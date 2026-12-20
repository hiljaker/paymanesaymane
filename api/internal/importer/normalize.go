package importer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/domain/value"
)

const (
	AmountModeSingle       = "SINGLE_AMOUNT"
	AmountModeDebitCredit  = "DEBIT_CREDIT"
	DateFormatDDMMYYYY     = "DD/MM/YYYY"
	DateFormatDDMMYYYYDash = "DD-MM-YYYY"
	DateFormatYYYYMMDD     = "YYYY-MM-DD"
	DateFormatMMDDYYYY     = "MM/DD/YYYY"
	NumberFormatID         = "id"
	NumberFormatEN         = "en"
	StatusValid            = "valid"
	StatusError            = "error"
	StatusDuplicate        = "duplicate"
	StatusIgnored          = "ignored"
)

var ErrInvalidMapping = errors.New("mapping impor tidak valid")

type Mapping struct {
	DateColumn        string `json:"dateColumn"`
	DescriptionColumn string `json:"descriptionColumn"`
	AmountMode        string `json:"amountMode"`
	AmountColumn      string `json:"amountColumn,omitempty"`
	DebitColumn       string `json:"debitColumn,omitempty"`
	CreditColumn      string `json:"creditColumn,omitempty"`
	DateFormat        string `json:"dateFormat"`
	NumberFormat      string `json:"numberFormat"`
}

func (m Mapping) Normalize() Mapping {
	normalized := Mapping{
		DateColumn:        strings.TrimSpace(m.DateColumn),
		DescriptionColumn: strings.TrimSpace(m.DescriptionColumn),
		AmountMode:        strings.ToUpper(strings.TrimSpace(m.AmountMode)),
		AmountColumn:      strings.TrimSpace(m.AmountColumn),
		DebitColumn:       strings.TrimSpace(m.DebitColumn),
		CreditColumn:      strings.TrimSpace(m.CreditColumn),
		DateFormat:        strings.ToUpper(strings.TrimSpace(m.DateFormat)),
		NumberFormat:      strings.ToLower(strings.TrimSpace(m.NumberFormat)),
	}
	if normalized.AmountMode == "" {
		normalized.AmountMode = AmountModeSingle
	}
	if normalized.DateFormat == "" {
		normalized.DateFormat = DateFormatDDMMYYYY
	}
	if normalized.NumberFormat == "" {
		normalized.NumberFormat = NumberFormatID
	}
	return normalized
}

func (m Mapping) Validate(columns []string) error {
	known := make(map[string]struct{}, len(columns))
	for _, column := range columns {
		known[column] = struct{}{}
	}
	require := func(name, field string) error {
		if name == "" {
			return fmt.Errorf("%w: %s wajib diisi", ErrInvalidMapping, field)
		}
		if _, ok := known[name]; !ok {
			return fmt.Errorf("%w: kolom %s (%s) tidak ada", ErrInvalidMapping, field, name)
		}
		return nil
	}
	if err := require(m.DateColumn, "dateColumn"); err != nil {
		return err
	}
	if err := require(m.DescriptionColumn, "descriptionColumn"); err != nil {
		return err
	}
	switch m.AmountMode {
	case AmountModeSingle:
		if err := require(m.AmountColumn, "amountColumn"); err != nil {
			return err
		}
	case AmountModeDebitCredit:
		if err := require(m.DebitColumn, "debitColumn"); err != nil {
			return err
		}
		if err := require(m.CreditColumn, "creditColumn"); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: amountMode tidak dikenal", ErrInvalidMapping)
	}
	switch m.DateFormat {
	case DateFormatDDMMYYYY, DateFormatDDMMYYYYDash, DateFormatYYYYMMDD, DateFormatMMDDYYYY:
	default:
		return fmt.Errorf("%w: dateFormat tidak dikenal", ErrInvalidMapping)
	}
	if m.NumberFormat != NumberFormatID && m.NumberFormat != NumberFormatEN {
		return fmt.Errorf("%w: numberFormat tidak dikenal", ErrInvalidMapping)
	}
	return nil
}

type PreviewRow struct {
	RowNumber             int
	Date                  string
	Amount                int64
	Description           string
	NormalizedDescription string
	Status                string
	ErrorCode             string
	ErrorMessage          string
	Fingerprint           string
}

type PreviewSummary struct {
	Rows           []PreviewRow
	ValidCount     int
	ErrorCount     int
	DuplicateCount int
	IgnoredCount   int
}

func Preview(
	rows []RawRow,
	mapping Mapping,
	budgetID uuid.UUID,
	periodStart, periodEnd value.LocalDate,
	existingFingerprints map[string]struct{},
) PreviewSummary {
	mapping = mapping.Normalize()
	index := make(map[string]int)
	// Kolom dicocokkan berdasarkan nama header dari pemanggil melalui ValidatedMapping.
	return previewWithIndex(rows, mapping, index, budgetID, periodStart, periodEnd, existingFingerprints)
}

func PreviewWithColumns(
	columns []string,
	rows []RawRow,
	mapping Mapping,
	budgetID uuid.UUID,
	periodStart, periodEnd value.LocalDate,
	existingFingerprints map[string]struct{},
) (PreviewSummary, error) {
	mapping = mapping.Normalize()
	if err := mapping.Validate(columns); err != nil {
		return PreviewSummary{}, err
	}
	index := make(map[string]int, len(columns))
	for i, column := range columns {
		index[column] = i
	}
	return previewWithIndex(rows, mapping, index, budgetID, periodStart, periodEnd, existingFingerprints), nil
}

func previewWithIndex(
	rows []RawRow,
	mapping Mapping,
	index map[string]int,
	budgetID uuid.UUID,
	periodStart, periodEnd value.LocalDate,
	existingFingerprints map[string]struct{},
) PreviewSummary {
	summary := PreviewSummary{Rows: make([]PreviewRow, 0, len(rows))}
	ordinals := make(map[string]int)
	for _, raw := range rows {
		result := PreviewRow{RowNumber: raw.Number}
		cell := func(column string) string {
			position, ok := index[column]
			if !ok || position >= len(raw.Cells) {
				return ""
			}
			return strings.TrimSpace(raw.Cells[position])
		}
		dateRaw := cell(mapping.DateColumn)
		date, err := parseImportDate(dateRaw, mapping.DateFormat)
		if err != nil {
			result.Status = StatusError
			result.ErrorCode = "INVALID_DATE"
			result.ErrorMessage = "Tanggal tidak valid untuk format " + mapping.DateFormat + "."
			summary.Rows = append(summary.Rows, result)
			summary.ErrorCount++
			continue
		}
		result.Date = date.String()

		var (
			amount    int64
			isExpense bool
			amountErr string
			amountMsg string
		)
		if mapping.AmountMode == AmountModeSingle {
			rawAmount := cell(mapping.AmountColumn)
			parsed, negative, code, message, parseErr := parseSignedAmount(rawAmount, mapping.NumberFormat)
			switch {
			case parseErr != nil:
				amountErr, amountMsg = code, message
			case negative && parsed > 0:
				amount = parsed
				isExpense = true
			default:
				result.Description = collapseWhitespace(cell(mapping.DescriptionColumn))
				result.NormalizedDescription = strings.ToLower(result.Description)
				result.Status = StatusIgnored
				result.ErrorCode = "NOT_EXPENSE"
				result.ErrorMessage = "Bukan pengeluaran (nominal positif/nol); baris diabaikan."
				summary.Rows = append(summary.Rows, result)
				summary.IgnoredCount++
				continue
			}
		} else {
			debitRaw := cell(mapping.DebitColumn)
			creditRaw := cell(mapping.CreditColumn)
			debit, debitSet, debitCode, debitMsg, debitErr := parseUnsignedAmount(debitRaw, mapping.NumberFormat)
			credit, creditSet, creditCode, creditMsg, creditErr := parseUnsignedAmount(creditRaw, mapping.NumberFormat)
			switch {
			case debitErr != nil:
				amountErr, amountMsg = debitCode, debitMsg
			case creditErr != nil:
				amountErr, amountMsg = creditCode, creditMsg
			case debitSet && creditSet:
				amountErr, amountMsg = "BOTH_DEBIT_CREDIT", "Kolom debit dan kredit terisi bersamaan."
			case debitSet && debit > 0:
				amount = debit
				isExpense = true
			case creditSet && credit > 0:
				result.Description = collapseWhitespace(cell(mapping.DescriptionColumn))
				result.NormalizedDescription = strings.ToLower(result.Description)
				result.Status = StatusIgnored
				result.ErrorCode = "CREDIT_NOT_EXPENSE"
				result.ErrorMessage = "Baris kredit bukan pengeluaran; baris diabaikan."
				summary.Rows = append(summary.Rows, result)
				summary.IgnoredCount++
				continue
			default:
				amountErr, amountMsg = "INVALID_AMOUNT", "Nominal debit kosong atau nol."
			}
		}
		if amountErr != "" {
			result.Description = collapseWhitespace(cell(mapping.DescriptionColumn))
			result.NormalizedDescription = strings.ToLower(result.Description)
			result.Status = StatusError
			result.ErrorCode = amountErr
			result.ErrorMessage = amountMsg
			summary.Rows = append(summary.Rows, result)
			summary.ErrorCount++
			continue
		}
		if amount <= 0 || value.Money(amount) > value.MaxMoney {
			result.Description = collapseWhitespace(cell(mapping.DescriptionColumn))
			result.NormalizedDescription = strings.ToLower(result.Description)
			result.Status = StatusError
			result.ErrorCode = "AMOUNT_OUT_OF_RANGE"
			result.ErrorMessage = "Nominal harus lebih dari 0 dan tidak melebihi batas."
			summary.Rows = append(summary.Rows, result)
			summary.ErrorCount++
			continue
		}
		result.Amount = amount
		result.Description = collapseWhitespace(cell(mapping.DescriptionColumn))
		result.NormalizedDescription = strings.ToLower(result.Description)
		if !periodStart.IsZero() && !periodEnd.IsZero() && (date.Before(periodStart) || date.After(periodEnd)) {
			result.Status = StatusError
			result.ErrorCode = "DATE_OUTSIDE_PERIOD"
			result.ErrorMessage = "Tanggal berada di luar periode anggaran."
			summary.Rows = append(summary.Rows, result)
			summary.ErrorCount++
			continue
		}
		_ = isExpense
		key := fmt.Sprintf("%s|%d|%s", result.Date, amount, result.NormalizedDescription)
		ordinal := ordinals[key]
		ordinals[key] = ordinal + 1
		result.Fingerprint = Fingerprint(budgetID, result.Date, amount, result.NormalizedDescription, ordinal)
		if _, exists := existingFingerprints[result.Fingerprint]; exists {
			result.Status = StatusDuplicate
			result.ErrorCode = "DUPLICATE_IMPORT"
			result.ErrorMessage = "Baris identik sudah pernah diimpor ke anggaran ini."
			summary.DuplicateCount++
		} else {
			result.Status = StatusValid
			summary.ValidCount++
		}
		summary.Rows = append(summary.Rows, result)
	}
	return summary
}

func Fingerprint(budgetID uuid.UUID, date string, amount int64, normalizedDescription string, ordinal int) string {
	payload := fmt.Sprintf("%s|%s|%d|%s|%d", budgetID.String(), date, amount, normalizedDescription, ordinal)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

func parseImportDate(raw, format string) (value.LocalDate, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return value.LocalDate{}, errors.New("tanggal kosong")
	}
	var layout string
	switch format {
	case DateFormatDDMMYYYY:
		layout = "02/01/2006"
	case DateFormatDDMMYYYYDash:
		layout = "02-01-2006"
	case DateFormatYYYYMMDD:
		layout = "2006-01-02"
	case DateFormatMMDDYYYY:
		layout = "01/02/2006"
	default:
		return value.LocalDate{}, errors.New("format tanggal tidak dikenal")
	}
	parsed, err := time.Parse(layout, raw)
	if err != nil {
		return value.LocalDate{}, err
	}
	if parsed.Year() < 1 || parsed.Year() > 9999 || parsed.Format(layout) != raw {
		return value.LocalDate{}, errors.New("tanggal tidak valid")
	}
	return value.NewLocalDate(parsed.Year(), parsed.Month(), parsed.Day())
}

func parseSignedAmount(raw, numberFormat string) (int64, bool, string, string, error) {
	text := strings.TrimSpace(strings.ReplaceAll(raw, "\u00a0", " "))
	if text == "" {
		return 0, false, "INVALID_AMOUNT", "Nominal kosong.", errors.New("amount kosong")
	}
	negative := false
	if strings.HasPrefix(text, "(") && strings.HasSuffix(text, ")") {
		negative = true
		text = strings.TrimSpace(text[1 : len(text)-1])
	}
	for range 3 {
		text = strings.TrimSpace(text)
		lower := strings.ToLower(text)
		switch {
		case strings.HasPrefix(lower, "rp"):
			text = strings.TrimSpace(text[2:])
		case strings.HasPrefix(lower, "idr"):
			text = strings.TrimSpace(text[3:])
		case strings.HasPrefix(lower, "-"):
			negative = !negative
			text = strings.TrimSpace(text[1:])
		case strings.HasPrefix(lower, "+"):
			text = strings.TrimSpace(text[1:])
		default:
			text = strings.TrimSpace(text)
		}
		if text != "" && !strings.HasPrefix(strings.ToLower(text), "rp") &&
			!strings.HasPrefix(strings.ToLower(text), "idr") && !strings.HasPrefix(text, "-") && !strings.HasPrefix(text, "+") {
			break
		}
	}
	text = strings.ReplaceAll(text, " ", "")
	if text == "" {
		return 0, false, "INVALID_AMOUNT", "Nominal tidak valid.", errors.New("amount kosong")
	}
	integerPart, fractionPart, errorCode, errorMessage := normalizeAmountDigits(text, numberFormat)
	if errorCode != "" {
		return 0, false, errorCode, errorMessage, errors.New(errorMessage)
	}
	if strings.Trim(fractionPart, "0") != "" {
		return 0, false, "AMOUNT_NOT_INTEGER", "Nominal memiliki pecahan sen; hanya Rupiah utuh yang didukung.", errors.New("nominal bukan rupiah utuh")
	}
	if integerPart == "" {
		integerPart = "0"
	}
	parsed, err := strconv.ParseInt(integerPart, 10, 64)
	if err != nil || parsed < 0 {
		return 0, false, "AMOUNT_OUT_OF_RANGE", "Nominal di luar jangkauan.", errors.New("nominal di luar jangkauan")
	}
	return parsed, negative, "", "", nil
}

func parseUnsignedAmount(raw, numberFormat string) (int64, bool, string, string, error) {
	text := strings.TrimSpace(strings.ReplaceAll(raw, "\u00a0", " "))
	if text == "" {
		return 0, false, "", "", nil
	}
	amount, negative, code, message, err := parseSignedAmount(text, numberFormat)
	if err != nil {
		return 0, true, code, message, err
	}
	if negative {
		return 0, true, "INVALID_AMOUNT", "Nominal debit/kredit tidak boleh negatif.", errors.New("nominal negatif")
	}
	if amount == 0 {
		return 0, false, "", "", nil
	}
	return amount, true, "", "", nil
}

func normalizeAmountDigits(text, numberFormat string) (string, string, string, string) {
	integerPart := text
	fractionPart := ""
	if numberFormat == NumberFormatID {
		integerPart = strings.ReplaceAll(text, ".", "")
		integerPart = strings.ReplaceAll(integerPart, ",", ".")
	} else {
		integerPart = strings.ReplaceAll(text, ",", "")
	}
	if strings.Count(integerPart, ".") > 1 {
		return "", "", "INVALID_AMOUNT", "Format nominal tidak valid."
	}
	if dot := strings.IndexByte(integerPart, '.'); dot >= 0 {
		fractionPart = integerPart[dot+1:]
		integerPart = integerPart[:dot]
	}
	if fractionPart == "" && strings.HasSuffix(integerPart, ".") {
		return "", "", "INVALID_AMOUNT", "Format nominal tidak valid."
	}
	for _, ch := range integerPart {
		if ch < '0' || ch > '9' {
			return "", "", "INVALID_AMOUNT", "Format nominal tidak valid."
		}
	}
	for _, ch := range fractionPart {
		if ch < '0' || ch > '9' {
			return "", "", "INVALID_AMOUNT", "Format nominal tidak valid."
		}
	}
	return integerPart, fractionPart, "", ""
}

func collapseWhitespace(value string) string {
	parts := strings.Fields(value)
	joined := strings.Join(parts, " ")
	if utf8.RuneCountInString(joined) > 200 {
		joined = string([]rune(joined)[:200])
	}
	return joined
}
