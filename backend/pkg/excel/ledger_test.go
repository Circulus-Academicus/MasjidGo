package excel

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestGenerateAndParseLedgerTemplate(t *testing.T) {
	data, err := GenerateLedgerTemplate()
	if err != nil {
		t.Fatalf("GenerateLedgerTemplate failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("generated template is empty")
	}

	rows, rowErrors, err := ParseLedgerExcel(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ParseLedgerExcel failed: %v", err)
	}
	if len(rowErrors) > 0 {
		t.Fatalf("unexpected row errors on template: %v", rowErrors)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 example rows, got %d", len(rows))
	}

	if rows[0].EntryDate != "2026-03-01" || rows[0].Direction != "in" || rows[0].Amount != 5000000 {
		t.Errorf("unexpected first row: %+v", rows[0])
	}
	if rows[1].EntryDate != "2026-03-02" || rows[1].Direction != "out" || rows[1].Amount != 750000 {
		t.Errorf("unexpected second row: %+v", rows[1])
	}
}

func TestParseLedgerExcel_ValidationErrors(t *testing.T) {
	f := excelize.NewFile()
	sheet := "Buku_Kas"
	f.SetSheetName("Sheet1", sheet)

	// Row 1 Header
	_ = f.SetCellValue(sheet, "A1", "Tanggal")
	_ = f.SetCellValue(sheet, "B1", "Jenis")
	_ = f.SetCellValue(sheet, "C1", "Nominal")
	_ = f.SetCellValue(sheet, "D1", "Keterangan")

	// Row 2: invalid date, invalid jenis, negative nominal, empty note
	_ = f.SetCellValue(sheet, "A2", "invalid-date")
	_ = f.SetCellValue(sheet, "B2", "Transfer")
	_ = f.SetCellValue(sheet, "C2", "-50000")
	_ = f.SetCellValue(sheet, "D2", "")

	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("failed to write buffer: %v", err)
	}

	rows, rowErrors, err := ParseLedgerExcel(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ParseLedgerExcel unexpected error: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("expected 0 valid rows, got %d", len(rows))
	}
	if len(rowErrors) != 4 {
		t.Errorf("expected 4 row errors, got %d: %+v", len(rowErrors), rowErrors)
	}
}
