package value

import (
	"fmt"
	"time"

	"github.com/hiljaker/paymanesaymane/api/internal/domain"
)

const localDateLayout = "2006-01-02"

// LocalDate adalah tanggal kalender tanpa waktu/zona, disimpan sebagai pukul 00:00 UTC.
// Flag valid membedakan tanggal nol dari tanggal sah 0001-01-01.
type LocalDate struct {
	date  time.Time
	valid bool
}

func NewLocalDate(year int, month time.Month, day int) (LocalDate, error) {
	if year < 1 || year > 9999 || month < time.January || month > time.December || day < 1 || day > 31 {
		return LocalDate{}, fmt.Errorf("tanggal %04d-%02d-%02d: %w", year, month, day, domain.ErrInvalidLocalDate)
	}
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if date.Year() != year || date.Month() != month || date.Day() != day {
		return LocalDate{}, fmt.Errorf("tanggal %04d-%02d-%02d: %w", year, month, day, domain.ErrInvalidLocalDate)
	}
	return LocalDate{date: date, valid: true}, nil
}

func ParseLocalDate(raw string) (LocalDate, error) {
	if len(raw) != len(localDateLayout) {
		return LocalDate{}, fmt.Errorf("parse tanggal lokal %q: %w", raw, domain.ErrInvalidLocalDate)
	}
	parsed, err := time.Parse(localDateLayout, raw)
	if err != nil {
		return LocalDate{}, fmt.Errorf("parse tanggal lokal %q: %w", raw, domain.ErrInvalidLocalDate)
	}
	if parsed.Year() < 1 || parsed.Format(localDateLayout) != raw {
		return LocalDate{}, fmt.Errorf("parse tanggal lokal %q: %w", raw, domain.ErrInvalidLocalDate)
	}
	return LocalDate{date: parsed, valid: true}, nil
}

func (d LocalDate) IsZero() bool {
	return !d.valid
}

func (d LocalDate) String() string {
	if !d.valid {
		return ""
	}
	return d.date.Format(localDateLayout)
}

func (d LocalDate) Year() int {
	return d.date.Year()
}

func (d LocalDate) Month() time.Month {
	return d.date.Month()
}

func (d LocalDate) Day() int {
	return d.date.Day()
}

func (d LocalDate) Weekday() time.Weekday {
	return d.date.Weekday()
}

// ISOWeekday mengembalikan 1 untuk Senin sampai 7 untuk Minggu, 0 untuk tanggal nol.
func (d LocalDate) ISOWeekday() int {
	if !d.valid {
		return 0
	}
	weekday := int(d.date.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func (d LocalDate) AddDays(days int) LocalDate {
	if !d.valid {
		return LocalDate{}
	}
	return LocalDate{date: d.date.AddDate(0, 0, days), valid: true}
}

func (d LocalDate) Before(other LocalDate) bool {
	return d.date.Before(other.date)
}

func (d LocalDate) After(other LocalDate) bool {
	return d.date.After(other.date)
}

func (d LocalDate) IsEqual(other LocalDate) bool {
	return d.valid == other.valid && d.date.Equal(other.date)
}

// DaysInclusive menghitung jumlah hari dari d sampai other inklusif; 0 bila salah satu nol.
func (d LocalDate) DaysInclusive(other LocalDate) int {
	if !d.valid || !other.valid {
		return 0
	}
	seconds := other.date.Unix() - d.date.Unix()
	return int(seconds/86400) + 1
}
