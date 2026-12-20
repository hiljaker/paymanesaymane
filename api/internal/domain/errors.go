package domain

import "errors"

var (
	ErrInvalidID              = errors.New("identitas tidak valid")
	ErrInvalidBudgetName      = errors.New("nama anggaran tidak valid")
	ErrInvalidBudgetAmount    = errors.New("jumlah anggaran tidak valid")
	ErrInvalidBudgetPeriod    = errors.New("periode anggaran tidak valid")
	ErrBudgetPeriodTooLong    = errors.New("periode anggaran melebihi 366 hari")
	ErrInvalidActiveDays      = errors.New("hari aktif tidak valid")
	ErrNoEligibleDays         = errors.New("anggaran harus memiliki minimal satu hari aktif")
	ErrInvalidAllocationMode  = errors.New("mode alokasi tidak dikenal")
	ErrInvalidExpenseAmount   = errors.New("jumlah pengeluaran tidak valid")
	ErrInvalidExpenseCategory = errors.New("kategori pengeluaran tidak dikenal")
	ErrExpenseNoteTooLong     = errors.New("catatan pengeluaran melebihi 200 karakter")
	ErrInvalidLocalDate       = errors.New("tanggal lokal tidak valid")
	ErrExpenseOutsidePeriod   = errors.New("pengeluaran berada di luar periode anggaran")
	ErrBudgetAlreadyClosed    = errors.New("periode anggaran sudah ditutup")
	ErrNilBudget              = errors.New("anggaran tidak boleh nil")
	ErrInvalidReferenceDate   = errors.New("tanggal referensi tidak valid")
	ErrInvalidReservedAmount  = errors.New("jumlah reservasi tidak boleh negatif")
	ErrInvalidClosureDate     = errors.New("tanggal tutup buku tidak valid")
)
