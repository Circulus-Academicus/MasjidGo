package usecase

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/excel"
)

type LedgerUsecase struct {
	ledgerRepo domain.LedgerRepository
	mosqueRepo domain.MosqueRepository
}

func NewLedgerUsecase(ledgerRepo domain.LedgerRepository, mosqueRepo ...domain.MosqueRepository) *LedgerUsecase {
	var mRepo domain.MosqueRepository
	if len(mosqueRepo) > 0 {
		mRepo = mosqueRepo[0]
	}
	return &LedgerUsecase{ledgerRepo: ledgerRepo, mosqueRepo: mRepo}
}

// ImportLedgerExcel parses an uploaded Excel file and inserts entries atomically
func (u *LedgerUsecase) ImportLedgerExcel(ctx context.Context, mosqueID, userID uuid.UUID, r io.Reader) (*domain.ImportLedgerResponse, error) {
	parsedRows, rowErrors, err := excel.ParseLedgerExcel(r)
	if err != nil {
		return nil, err
	}

	if len(rowErrors) > 0 {
		return nil, domain.NewAppError(422, "EXCEL_VALIDATION_ERROR", "Data file Excel tidak valid", rowErrors)
	}

	entries := make([]domain.LedgerEntry, len(parsedRows))
	for i, row := range parsedRows {
		entryID, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}

		entries[i] = domain.LedgerEntry{
			ID:        entryID,
			MosqueID:  mosqueID,
			Direction: row.Direction,
			Source:    row.Source,
			Amount:    row.Amount,
			CreatedBy: userID,
			EntryDate: row.EntryDate,
			Note:      row.Note,
		}
	}

	if err := u.ledgerRepo.CreateEntriesBatch(ctx, entries); err != nil {
		return nil, err
	}

	return &domain.ImportLedgerResponse{
		Message:       "Data buku kas berhasil diimpor",
		TotalImported: len(entries),
	}, nil
}

func (u *LedgerUsecase) CreateReversal(ctx context.Context, entryID, userID uuid.UUID, req *domain.CreateReversalRequest) (*domain.LedgerEntry, error) {
	original, err := u.ledgerRepo.GetEntryByID(ctx, entryID)
	if err != nil {
		return nil, err
	}

	if original.Source == domain.LedgerSourceReversal {
		return nil, domain.NewAppError(400, "CANNOT_REVERSE_REVERSAL", "Entri pembalik tidak dapat dibalik kembali")
	}

	revID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	// Reverse direction: in -> out, out -> in
	revDirection := domain.LedgerDirectionIn
	if original.Direction == domain.LedgerDirectionIn {
		revDirection = domain.LedgerDirectionOut
	}

	revNote := fmt.Sprintf("Koreksi entri %s: %s", original.ID, req.Note)
	today := time.Now().UTC().Format("2006-01-02")

	reversalEntry := &domain.LedgerEntry{
		ID:         revID,
		MosqueID:   original.MosqueID,
		Direction:  revDirection,
		Source:     domain.LedgerSourceReversal,
		Amount:     original.Amount,
		ReversesID: &original.ID,
		CreatedBy:  userID,
		EntryDate:  today,
		Note:       revNote,
	}

	if err := u.ledgerRepo.CreateEntry(ctx, reversalEntry); err != nil {
		return nil, err
	}

	return reversalEntry, nil
}

func (u *LedgerUsecase) ListEntries(ctx context.Context, filter domain.LedgerFilter) ([]domain.LedgerEntry, *domain.LedgerSummary, error) {
	entries, err := u.ledgerRepo.ListEntries(ctx, filter)
	if err != nil {
		return nil, nil, err
	}

	summary, err := u.ledgerRepo.GetSummary(ctx, filter.MosqueID)
	if err != nil {
		return nil, nil, err
	}

	return entries, summary, nil
}

func (u *LedgerUsecase) GetPublicSummary(ctx context.Context, mosqueID uuid.UUID) (*domain.LedgerSummary, error) {
	if u.mosqueRepo != nil {
		mosque, err := u.mosqueRepo.GetByID(ctx, mosqueID)
		if err != nil {
			return nil, err
		}
		if mosque.Status != domain.MosqueStatusVerified {
			return nil, domain.ErrMosqueNotVerified
		}
	}
	return u.ledgerRepo.GetSummary(ctx, mosqueID)
}
