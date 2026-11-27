package domain

import (
	"context"

	"github.com/google/uuid"
)

type LedgerDirection string

const (
	LedgerDirectionIn  LedgerDirection = "in"
	LedgerDirectionOut LedgerDirection = "out"
)

type LedgerSource string

const (
	LedgerSourceTromol   LedgerSource = "tromol"
	LedgerSourceDonation LedgerSource = "donation"
	LedgerSourceExpense  LedgerSource = "expense"
	LedgerSourceReversal LedgerSource = "reversal"
)

type LedgerEntry struct {
	ID          uuid.UUID       `json:"id"`
	MosqueID    uuid.UUID       `json:"mosque_id"`
	Direction   LedgerDirection `json:"direction"`
	Source      LedgerSource    `json:"source"`
	Amount      int64           `json:"amount"`
	DonationID  *uuid.UUID      `json:"donation_id,omitempty"`
	ReversesID  *uuid.UUID      `json:"reverses_id,omitempty"`
	CreatedBy   uuid.UUID       `json:"created_by"`
	EntryDate   string          `json:"entry_date"` // YYYY-MM-DD
	Note        string          `json:"note"`
	CreatedUser *User           `json:"created_user,omitempty"`
}

type ExcelRowError struct {
	Row     int    `json:"row"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

type ImportLedgerResponse struct {
	Message       string `json:"message"`
	TotalImported int    `json:"total_imported"`
}

type CreateReversalRequest struct {
	Note string `json:"note" validate:"required,min=3"`
}

type LedgerSummary struct {
	TotalIn  int64 `json:"total_in"`
	TotalOut int64 `json:"total_out"`
	Balance  int64 `json:"balance"`
}

type LedgerFilter struct {
	MosqueID  uuid.UUID
	StartDate *string
	EndDate   *string
	Limit     int
	Offset    int
}

type LedgerRepository interface {
	CreateEntry(ctx context.Context, entry *LedgerEntry) error
	CreateEntriesBatch(ctx context.Context, entries []LedgerEntry) error
	GetEntryByID(ctx context.Context, id uuid.UUID) (*LedgerEntry, error)
	ListEntries(ctx context.Context, filter LedgerFilter) ([]LedgerEntry, error)
	GetSummary(ctx context.Context, mosqueID uuid.UUID) (*LedgerSummary, error)
}
