package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type MosqueStatus string

const (
	MosqueStatusPending   MosqueStatus = "pending"
	MosqueStatusVerified  MosqueStatus = "verified"
	MosqueStatusSuspended MosqueStatus = "suspended"
)

type MemberRole string

const (
	MemberRoleOwner     MemberRole = "owner"
	MemberRoleTreasurer MemberRole = "treasurer"
	MemberRoleCommittee MemberRole = "committee"
)

type VerificationStatus string

const (
	VerificationStatusSubmitted VerificationStatus = "submitted"
	VerificationStatusApproved  VerificationStatus = "approved"
	VerificationStatusRejected  VerificationStatus = "rejected"
)

type Mosque struct {
	ID            uuid.UUID    `json:"id"`
	Name          string       `json:"name"`
	Slug          string       `json:"slug"`
	Address       string       `json:"address"`
	Lat           float64      `json:"lat"`
	Lng           float64      `json:"lng"`
	Status        MosqueStatus `json:"status"`
	QrisRef       *string      `json:"qris_ref,omitempty"`
	CoverImageURL *string      `json:"cover_image_url,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
	Distance      *float64     `json:"distance_meters,omitempty"`
}

type MosqueMember struct {
	ID         uuid.UUID  `json:"id"`
	MosqueID   uuid.UUID  `json:"mosque_id"`
	UserID     uuid.UUID  `json:"user_id"`
	MemberRole MemberRole `json:"member_role"`
	CreatedAt  time.Time  `json:"created_at"`
	User       *User      `json:"user,omitempty"`
	Mosque     *Mosque    `json:"mosque,omitempty"`
}

type MosqueVerification struct {
	ID                  uuid.UUID          `json:"id"`
	MosqueID            uuid.UUID          `json:"mosque_id"`
	SkDocumentURL       string             `json:"sk_document_url"`
	DocumentURL         string             `json:"document_url,omitempty"`
	DocumentContentType string             `json:"document_content_type,omitempty"`
	DocumentExt         string             `json:"document_ext,omitempty"`
	DmiNumber           *string            `json:"dmi_number,omitempty"`
	Status              VerificationStatus `json:"status"`
	ReviewedBy          *uuid.UUID         `json:"reviewed_by,omitempty"`
	ReviewNote          *string            `json:"review_note,omitempty"`
	ReviewedAt          *time.Time         `json:"reviewed_at,omitempty"`
	Mosque              *Mosque            `json:"mosque,omitempty"`
}

// DTOs
type CreateMosqueRequest struct {
	Name          string  `json:"name" validate:"required,min=3,max=150"`
	Slug          string  `json:"slug" validate:"required,min=3,max=150"`
	Address       string  `json:"address" validate:"required"`
	Lat           float64 `json:"lat" validate:"required,latitude"`
	Lng           float64 `json:"lng" validate:"required,longitude"`
	QrisRef       *string `json:"qris_ref,omitempty"`
	DmiNumber     *string `json:"dmi_number,omitempty"`
	SkDocumentURL *string `json:"sk_document_url,omitempty"`
}

type UpdateMosqueRequest struct {
	Name    *string  `json:"name,omitempty" validate:"omitempty,min=3,max=150"`
	Address *string  `json:"address,omitempty"`
	Lat     *float64 `json:"lat,omitempty" validate:"omitempty,latitude"`
	Lng     *float64 `json:"lng,omitempty" validate:"omitempty,longitude"`
	QrisRef *string  `json:"qris_ref,omitempty"`
}

type VerificationRequest struct {
	SkDocumentURL string  `json:"sk_document_url" validate:"required"`
	DmiNumber     *string `json:"dmi_number,omitempty"`
}

type VerificationReviewRequest struct {
	ReviewNote *string `json:"review_note,omitempty"`
}

type MemberInviteRequest struct {
	Phone      string     `json:"phone" validate:"required"`
	MemberRole MemberRole `json:"member_role" validate:"required,oneof=owner treasurer committee"`
}

type MemberRoleUpdateRequest struct {
	MemberRole MemberRole `json:"member_role" validate:"required,oneof=owner treasurer committee"`
}

type MosqueFilter struct {
	Lat      *float64
	Lng      *float64
	RadiusKM *float64
	Search   *string
	Status   *MosqueStatus
	Limit    int
	Offset   int
}

type MosqueRepository interface {
	Create(ctx context.Context, mosque *Mosque, ownerID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*Mosque, error)
	GetBySlug(ctx context.Context, slug string) (*Mosque, error)
	Update(ctx context.Context, mosque *Mosque) error
	UpdateCoverImage(ctx context.Context, id uuid.UUID, coverImageURL string) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status MosqueStatus) error
	List(ctx context.Context, filter MosqueFilter) ([]Mosque, error)
	
	// Member
	AddMember(ctx context.Context, member *MosqueMember) error
	RemoveMember(ctx context.Context, mosqueID, userID uuid.UUID) error
	UpdateMemberRole(ctx context.Context, mosqueID, userID uuid.UUID, role MemberRole) error
	GetMember(ctx context.Context, mosqueID, userID uuid.UUID) (*MosqueMember, error)
	ListMembers(ctx context.Context, mosqueID uuid.UUID) ([]MosqueMember, error)
	ListUserMosques(ctx context.Context, userID uuid.UUID) ([]MosqueMember, error)

	// Verification
	UpsertVerification(ctx context.Context, verif *MosqueVerification) error
	GetVerificationByMosqueID(ctx context.Context, mosqueID uuid.UUID) (*MosqueVerification, error)
	GetVerificationByID(ctx context.Context, id uuid.UUID) (*MosqueVerification, error)
	ListVerifications(ctx context.Context, status *VerificationStatus) ([]MosqueVerification, error)
	UpdateVerificationStatus(ctx context.Context, id uuid.UUID, status VerificationStatus, reviewerID uuid.UUID, note *string) error
}
