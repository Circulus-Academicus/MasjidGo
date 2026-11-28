package excel

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/xuri/excelize/v2"
)

type ParsedLedgerRow struct {
	RowNumber int                    `json:"row_number"`
	EntryDate string                 `json:"entry_date"` // YYYY-MM-DD
	Direction domain.LedgerDirection `json:"direction"`  // in / out
	Source    domain.LedgerSource    `json:"source"`     // tromol / expense
	Amount    int64                  `json:"amount"`
	Note      string                 `json:"note"`
}

var nonNumericRegex = regexp.MustCompile(`[^0-9]`)

// GenerateLedgerTemplate produces a template Excel file with Buku_Kas sheet
func GenerateLedgerTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Buku_Kas"
	f.SetSheetName("Sheet1", sheetName)

	// Set column headers
	headers := []string{"Tanggal", "Jenis", "Nominal", "Keterangan"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheetName, cell, h)
	}

	// Example rows
	_ = f.SetCellValue(sheetName, "A2", "2026-03-01")
	_ = f.SetCellValue(sheetName, "B2", "Masuk")
	_ = f.SetCellValue(sheetName, "C2", 5000000)
	_ = f.SetCellValue(sheetName, "D2", "Kotak Infaq Jumat")

	_ = f.SetCellValue(sheetName, "A3", "2026-03-02")
	_ = f.SetCellValue(sheetName, "B3", "Keluar")
	_ = f.SetCellValue(sheetName, "C3", 750000)
	_ = f.SetCellValue(sheetName, "D3", "Beli perlengkapan kebersihan dan sabun")

	// Set column widths
	_ = f.SetColWidth(sheetName, "A", "A", 16)
	_ = f.SetColWidth(sheetName, "B", "B", 14)
	_ = f.SetColWidth(sheetName, "C", "C", 18)
	_ = f.SetColWidth(sheetName, "D", "D", 40)

	// Add data validation for Column B (Jenis) dropdown "Masuk,Keluar"
	dv := excelize.NewDataValidation(true)
	dv.Sqref = "B2:B501"
	_ = dv.SetDropList([]string{"Masuk", "Keluar"})
	dv.ShowErrorMessage = true
	errTitle := "Pilihan Jenis Salah"
	errMsg := "Pilih 'Masuk' atau 'Keluar'"
	dv.ErrorTitle = &errTitle
	dv.Error = &errMsg
	_ = f.AddDataValidation(sheetName, dv)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ParseLedgerExcel reads an uploaded Excel file, validating max 2MB and max 500 rows.
func ParseLedgerExcel(r io.Reader) ([]ParsedLedgerRow, []domain.ExcelRowError, error) {
	// 1. Check max size 2 MB
	const maxBytes = 2 * 1024 * 1024
	lr := io.LimitReader(r, int64(maxBytes)+1)
	content, err := io.ReadAll(lr)
	if err != nil {
		return nil, nil, domain.NewAppError(400, "READ_ERROR", "Gagal membaca berkas Excel")
	}
	if len(content) > maxBytes {
		return nil, nil, domain.NewAppError(400, "FILE_TOO_LARGE", "Ukuran file Excel maksimal 2 MB")
	}

	f, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		return nil, nil, domain.NewAppError(400, "INVALID_EXCEL", "Berkas bukan format spreadsheet Excel (.xlsx) yang valid")
	}
	defer f.Close()

	// Locate sheet "Buku_Kas" or fallback to first sheet
	sheetName := "Buku_Kas"
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return nil, nil, domain.NewAppError(400, "EMPTY_EXCEL", "File Excel tidak memiliki lembar kerja (sheet)")
	}
	found := false
	for _, s := range sheetList {
		if s == sheetName {
			found = true
			break
		}
	}
	if !found {
		sheetName = sheetList[0]
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, nil, domain.NewAppError(400, "READ_ERROR", "Gagal membaca lembar kerja Excel")
	}

	if len(rows) <= 1 {
		return nil, nil, domain.NewAppError(400, "EMPTY_EXCEL", "File Excel tidak memiliki baris data (hanya header atau kosong)")
	}

	var parsedRows []ParsedLedgerRow
	var rowErrors []domain.ExcelRowError
	dataRowCount := 0

	// Loop rows starting from row 2 (index 1)
	for i := 1; i < len(rows); i++ {
		rowNum := i + 1
		row := rows[i]

		// Check if entirely empty row
		isEmpty := true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				isEmpty = false
				break
			}
		}
		if isEmpty {
			continue
		}

		dataRowCount++
		if dataRowCount > 500 {
			return nil, nil, domain.NewAppError(400, "MAX_ROWS_EXCEEDED", "Maksimal 500 baris data per impor file Excel")
		}

		var colA, colB, colC, colD string
		if len(row) > 0 {
			colA = strings.TrimSpace(row[0])
		}
		if len(row) > 1 {
			colB = strings.TrimSpace(row[1])
		}
		if len(row) > 2 {
			colC = strings.TrimSpace(row[2])
		}
		if len(row) > 3 {
			colD = strings.TrimSpace(row[3])
		}

		// 1. Column A (Tanggal)
		var entryDate string
		if colA == "" {
			rowErrors = append(rowErrors, domain.ExcelRowError{
				Row:     rowNum,
				Column:  "A (Tanggal)",
				Message: "Tanggal wajib diisi",
			})
		} else {
			parsedDate, err := parseExcelDate(colA)
			if err != nil {
				rowErrors = append(rowErrors, domain.ExcelRowError{
					Row:     rowNum,
					Column:  "A (Tanggal)",
					Message: fmt.Sprintf("Format tanggal '%s' tidak valid. Gunakan format YYYY-MM-DD", colA),
				})
			} else {
				entryDate = parsedDate
			}
		}

		// 2. Column B (Jenis)
		var direction domain.LedgerDirection
		var source domain.LedgerSource
		if colB == "" {
			rowErrors = append(rowErrors, domain.ExcelRowError{
				Row:     rowNum,
				Column:  "B (Jenis)",
				Message: "Jenis wajib diisi ('Masuk' atau 'Keluar')",
			})
		} else if strings.EqualFold(colB, "masuk") || strings.EqualFold(colB, "in") {
			direction = domain.LedgerDirectionIn
			source = domain.LedgerSourceTromol
		} else if strings.EqualFold(colB, "keluar") || strings.EqualFold(colB, "out") {
			direction = domain.LedgerDirectionOut
			source = domain.LedgerSourceExpense
		} else {
			rowErrors = append(rowErrors, domain.ExcelRowError{
				Row:     rowNum,
				Column:  "B (Jenis)",
				Message: fmt.Sprintf("Jenis '%s' tidak valid. Pilih 'Masuk' atau 'Keluar'", colB),
			})
		}

		// 3. Column C (Nominal)
		var amount int64
		if colC == "" {
			rowErrors = append(rowErrors, domain.ExcelRowError{
				Row:     rowNum,
				Column:  "C (Nominal)",
				Message: "Nominal wajib diisi",
			})
		} else {
			parsedAmount, err := parseExcelAmount(colC)
			if err != nil || parsedAmount <= 0 {
				rowErrors = append(rowErrors, domain.ExcelRowError{
					Row:     rowNum,
					Column:  "C (Nominal)",
					Message: fmt.Sprintf("Nominal '%s' tidak valid. Harus angka bulat positif > 0", colC),
				})
			} else {
				amount = parsedAmount
			}
		}

		// 4. Column D (Keterangan)
		if colD == "" {
			rowErrors = append(rowErrors, domain.ExcelRowError{
				Row:     rowNum,
				Column:  "D (Keterangan)",
				Message: "Keterangan wajib diisi",
			})
		}

		if len(rowErrors) == 0 {
			parsedRows = append(parsedRows, ParsedLedgerRow{
				RowNumber: rowNum,
				EntryDate: entryDate,
				Direction: direction,
				Source:    source,
				Amount:    amount,
				Note:      colD,
			})
		}
	}

	if dataRowCount == 0 {
		return nil, nil, domain.NewAppError(400, "EMPTY_EXCEL", "Tidak ada baris data valid yang ditemukan di berkas Excel")
	}

	return parsedRows, rowErrors, nil
}

func parseExcelDate(val string) (string, error) {
	val = strings.TrimSpace(val)

	// Try standard YYYY-MM-DD
	if t, err := time.Parse("2006-01-02", val); err == nil {
		return t.Format("2006-01-02"), nil
	}

	// Try DD/MM/YYYY
	if t, err := time.Parse("02/01/2006", val); err == nil {
		return t.Format("2006-01-02"), nil
	}

	// Try DD-MM-YYYY
	if t, err := time.Parse("02-01-2006", val); err == nil {
		return t.Format("2006-01-02"), nil
	}

	// Try Excel date serial number (e.g. 45352)
	if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 && f < 100000 {
		t, err := excelize.ExcelDateToTime(f, false)
		if err == nil {
			return t.Format("2006-01-02"), nil
		}
	}

	return "", fmt.Errorf("invalid date format")
}

func parseExcelAmount(val string) (int64, error) {
	val = strings.TrimSpace(val)
	if strings.Contains(val, "-") {
		return 0, fmt.Errorf("nominal cannot be negative")
	}

	// Remove Rp, spaces, dots, etc.
	// If it contains decimal like ".00" or ",00" at end, strip it
	if strings.HasSuffix(val, ".00") || strings.HasSuffix(val, ",00") {
		val = val[:len(val)-3]
	}

	// Extract only digits
	digits := nonNumericRegex.ReplaceAllString(val, "")
	if digits == "" {
		// Maybe scientific notation or float
		if f, err := strconv.ParseFloat(val, 64); err == nil && f > 0 && f <= math.MaxInt64 {
			return int64(math.Round(f)), nil
		}
		return 0, fmt.Errorf("no numeric value found")
	}

	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, err
	}
	return n, nil
}
