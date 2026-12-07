package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
)

var (
	relativeFilePathRegex = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.-]*:|/)|\.\.`)
)

type MosqueUsecase struct {
	mosqueRepo domain.MosqueRepository
	userRepo   domain.UserRepository
}

func NewMosqueUsecase(
	mosqueRepo domain.MosqueRepository,
	userRepo domain.UserRepository,
) *MosqueUsecase {
	return &MosqueUsecase{
		mosqueRepo: mosqueRepo,
		userRepo:   userRepo,
	}
}

func (u *MosqueUsecase) CreateMosque(ctx context.Context, ownerID uuid.UUID, req *domain.CreateMosqueRequest) (*domain.Mosque, error) {
	// Check slug
	existing, _ := u.mosqueRepo.GetBySlug(ctx, req.Slug)
	if existing != nil {
		return nil, domain.NewAppError(409, "SLUG_EXISTS", "Slug masjid sudah digunakan, silakan pilih slug lain")
	}

	mosqueID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	mosque := &domain.Mosque{
		ID:        mosqueID,
		Name:      req.Name,
		Slug:      req.Slug,
		Address:   req.Address,
		Lat:       req.Lat,
		Lng:       req.Lng,
		Status:    domain.MosqueStatusPending,
		QrisRef:   req.QrisRef,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.mosqueRepo.Create(ctx, mosque, ownerID); err != nil {
		return nil, err
	}

	// Auto-submit verification if SK or DMI number provided on onboarding
	if (req.SkDocumentURL != nil && *req.SkDocumentURL != "") || (req.DmiNumber != nil && *req.DmiNumber != "") {
		skURL := "private/kyc/sk-dummy.pdf"
		if req.SkDocumentURL != nil && *req.SkDocumentURL != "" {
			skURL = *req.SkDocumentURL
		}
		verifID, err := uuid.NewV7()
		if err == nil {
			verif := &domain.MosqueVerification{
				ID:            verifID,
				MosqueID:      mosqueID,
				SkDocumentURL: skURL,
				DmiNumber:     req.DmiNumber,
				Status:        domain.VerificationStatusSubmitted,
			}
			_ = u.mosqueRepo.UpsertVerification(ctx, verif)
		}
	}

	return mosque, nil
}

func (u *MosqueUsecase) GetMosqueByID(ctx context.Context, id uuid.UUID) (*domain.Mosque, error) {
	return u.mosqueRepo.GetByID(ctx, id)
}

func (u *MosqueUsecase) IsMember(ctx context.Context, mosqueID, userID uuid.UUID) bool {
	member, err := u.mosqueRepo.GetMember(ctx, mosqueID, userID)
	return err == nil && member != nil
}

func (u *MosqueUsecase) UpdateMosque(ctx context.Context, id uuid.UUID, req *domain.UpdateMosqueRequest) (*domain.Mosque, error) {
	mosque, err := u.mosqueRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		mosque.Name = *req.Name
	}
	if req.Address != nil && strings.TrimSpace(*req.Address) != "" {
		mosque.Address = *req.Address
	}
	if req.Lat != nil {
		mosque.Lat = *req.Lat
	}
	if req.Lng != nil {
		mosque.Lng = *req.Lng
	}
	if req.QrisRef != nil {
		mosque.QrisRef = req.QrisRef
	}

	if err := u.mosqueRepo.Update(ctx, mosque); err != nil {
		return nil, err
	}

	return mosque, nil
}

func (u *MosqueUsecase) UpdateCoverImage(ctx context.Context, id uuid.UUID, coverImageURL string) (*domain.Mosque, error) {
	mosque, err := u.mosqueRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := u.mosqueRepo.UpdateCoverImage(ctx, id, coverImageURL); err != nil {
		return nil, err
	}

	mosque.CoverImageURL = &coverImageURL
	return mosque, nil
}

func (u *MosqueUsecase) ListMosques(ctx context.Context, filter domain.MosqueFilter) ([]domain.Mosque, error) {
	return u.mosqueRepo.List(ctx, filter)
}

// Members
func (u *MosqueUsecase) InviteMember(ctx context.Context, mosqueID uuid.UUID, req *domain.MemberInviteRequest) (*domain.MosqueMember, error) {
	normalizedPhone, err := validator.NormalizePhone(req.Phone)
	if err != nil {
		return nil, domain.NewAppError(400, "INVALID_PHONE", err.Error())
	}

	targetUser, err := u.userRepo.GetByPhone(ctx, normalizedPhone)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			inviteURL := fmt.Sprintf("https://masjidgo.id/register?phone=%s", normalizedPhone)
			return nil, domain.NewAppError(404, "USER_NOT_FOUND", "Pengguna belum terdaftar", map[string]string{
				"invite_url": inviteURL,
			})
		}
		return nil, err
	}

	// Check if already a member
	existingMember, _ := u.mosqueRepo.GetMember(ctx, mosqueID, targetUser.ID)
	if existingMember != nil {
		return nil, domain.NewAppError(409, "MEMBER_EXISTS", "Pengguna sudah menjadi pengurus di masjid ini")
	}

	memberID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	member := &domain.MosqueMember{
		ID:         memberID,
		MosqueID:   mosqueID,
		UserID:     targetUser.ID,
		MemberRole: req.MemberRole,
		CreatedAt:  time.Now().UTC(),
		User:       targetUser,
	}

	if err := u.mosqueRepo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return member, nil
}

func (u *MosqueUsecase) RemoveMember(ctx context.Context, mosqueID, userID uuid.UUID) error {
	return u.mosqueRepo.RemoveMember(ctx, mosqueID, userID)
}

func (u *MosqueUsecase) UpdateMemberRole(ctx context.Context, mosqueID, userID uuid.UUID, newRole domain.MemberRole) error {
	target, err := u.mosqueRepo.GetMember(ctx, mosqueID, userID)
	if err != nil {
		return err
	}

	if target.MemberRole == domain.MemberRoleOwner && newRole != domain.MemberRoleOwner {
		members, err := u.mosqueRepo.ListMembers(ctx, mosqueID)
		if err != nil {
			return err
		}
		ownerCount := 0
		for _, m := range members {
			if m.MemberRole == domain.MemberRoleOwner {
				ownerCount++
			}
		}
		if ownerCount <= 1 {
			return domain.NewAppError(400, "LAST_OWNER_PROTECTED", "Masjid wajib memiliki minimal 1 pengurus dengan peran owner")
		}
	}

	return u.mosqueRepo.UpdateMemberRole(ctx, mosqueID, userID, newRole)
}

func (u *MosqueUsecase) ListMembers(ctx context.Context, mosqueID uuid.UUID) ([]domain.MosqueMember, error) {
	return u.mosqueRepo.ListMembers(ctx, mosqueID)
}

// Verification KYC
func (u *MosqueUsecase) SubmitVerification(ctx context.Context, mosqueID uuid.UUID, req *domain.VerificationRequest) (*domain.MosqueVerification, error) {
	// Relative path check: cannot start with scheme or '/', cannot contain '..'
	if relativeFilePathRegex.MatchString(req.SkDocumentURL) {
		return nil, domain.NewAppError(400, "INVALID_FILE_PATH", "Path berkas harus relatif (bukan URL absolut, tidak diawali slash, dan tidak mengandung ..)")
	}

	verifID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	verif := &domain.MosqueVerification{
		ID:            verifID,
		MosqueID:      mosqueID,
		SkDocumentURL: req.SkDocumentURL,
		DmiNumber:     req.DmiNumber,
		Status:        domain.VerificationStatusSubmitted,
	}

	if err := u.mosqueRepo.UpsertVerification(ctx, verif); err != nil {
		return nil, err
	}

	return verif, nil
}

func (u *MosqueUsecase) GetVerification(ctx context.Context, mosqueID uuid.UUID) (*domain.MosqueVerification, error) {
	return u.mosqueRepo.GetVerificationByMosqueID(ctx, mosqueID)
}
