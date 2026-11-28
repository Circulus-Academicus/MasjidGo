package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type DutyUsecase struct {
	dutyRepo   domain.DutyRepository
	mosqueRepo domain.MosqueRepository
}

func NewDutyUsecase(dutyRepo domain.DutyRepository, mosqueRepo domain.MosqueRepository) *DutyUsecase {
	return &DutyUsecase{
		dutyRepo:   dutyRepo,
		mosqueRepo: mosqueRepo,
	}
}

func (u *DutyUsecase) SetDutyRosters(ctx context.Context, mosqueID uuid.UUID, items []domain.DutyRosterItem) error {
	for _, item := range items {
		rosterID, err := uuid.NewV7()
		if err != nil {
			return err
		}

		roster := &domain.DutyRoster{
			ID:       rosterID,
			MosqueID: mosqueID,
			UserID:   item.UserID,
			Duty:     item.Duty,
			Prayer:   item.Prayer,
			DutyDate: item.DutyDate,
			Status:   domain.DutyStatusScheduled,
		}

		if err := u.dutyRepo.UpsertRoster(ctx, roster); err != nil {
			return err
		}
	}
	return nil
}

func (u *DutyUsecase) ListDutyRosters(ctx context.Context, mosqueID uuid.UUID, startDate, endDate string) ([]domain.DutyRoster, error) {
	return u.dutyRepo.ListRosters(ctx, mosqueID, startDate, endDate)
}

func (u *DutyUsecase) RequestSwap(ctx context.Context, rosterID, fromUserID, toUserID uuid.UUID) (*domain.DutySwap, error) {
	roster, err := u.dutyRepo.GetRosterByID(ctx, rosterID)
	if err != nil {
		return nil, err
	}

	if roster.UserID != fromUserID {
		return nil, domain.NewAppError(403, "FORBIDDEN", "Anda hanya dapat mengajukan tukar jadwal milik Anda sendiri")
	}

	// Check if already has a pending swap
	existing, _ := u.dutyRepo.GetPendingSwapByRosterID(ctx, rosterID)
	if existing != nil {
		return nil, domain.NewAppError(409, "SWAP_PENDING", "Pengajuan tukar jadwal untuk sesi ini sedang menunggu persetujuan")
	}

	swapID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	swap := &domain.DutySwap{
		ID:       swapID,
		RosterID: rosterID,
		ToUserID: toUserID,
		Status:   domain.SwapStatusPending,
	}

	if err := u.dutyRepo.CreateSwap(ctx, swap); err != nil {
		return nil, err
	}

	return swap, nil
}

func (u *DutyUsecase) ProcessSwapDecision(ctx context.Context, swapID uuid.UUID, decision domain.SwapStatus) error {
	swap, err := u.dutyRepo.GetSwapByID(ctx, swapID)
	if err != nil {
		return err
	}

	if swap.Status != domain.SwapStatusPending {
		return domain.NewAppError(400, "SWAP_NOT_PENDING", "Pengajuan tukar jadwal ini sudah diproses")
	}

	if decision == domain.SwapStatusApproved {
		// Update duty_rosters user_id and status = 'swapped'
		if err := u.dutyRepo.UpdateRosterUser(ctx, swap.RosterID, swap.ToUserID, domain.DutyStatusSwapped); err != nil {
			return err
		}
	}

	return u.dutyRepo.UpdateSwapStatus(ctx, swapID, decision)
}

func (u *DutyUsecase) ListSwapsByMosque(ctx context.Context, mosqueID uuid.UUID) ([]domain.DutySwap, error) {
	return u.dutyRepo.ListSwapsByMosque(ctx, mosqueID)
}
