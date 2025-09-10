package persistence

import (
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
	"gorm.io/gorm"
)

// TravelerModel is the GORM model for travelers
type TravelerModel struct {
	gorm.Model
	Email              string `gorm:"index;not null"`
	ExternalTripID     *string
	TravelerCreatedAt  time.Time `gorm:"index;not null"`
	InvitationSentAt   *time.Time
	LoggedInAt         *time.Time `gorm:"index"`
	EsimInstalledAt    *time.Time `gorm:"index"`
	DataUsageStartedAt *time.Time `gorm:"index"`
	FirstToppedUpAt    *time.Time `gorm:"index"`
	GiftZone           *string    `gorm:"index"`
	DepartureDate      *time.Time `gorm:"index"`
	ReturnDate         *time.Time
	Language           *string `gorm:"index"`
	TravelPartnerName  string  `gorm:"not null"`
}

// TableName specifies the table name
func (TravelerModel) TableName() string {
	return "travelers"
}

// ToEntity converts GORM model to domain entity
func (m *TravelerModel) ToEntity() *entities.Traveler {
	return &entities.Traveler{
		ID:                 m.ID,
		Email:              m.Email,
		ExternalTripID:     m.ExternalTripID,
		TravelerCreatedAt:  m.TravelerCreatedAt,
		InvitationSentAt:   m.InvitationSentAt,
		LoggedInAt:         m.LoggedInAt,
		EsimInstalledAt:    m.EsimInstalledAt,
		DataUsageStartedAt: m.DataUsageStartedAt,
		FirstToppedUpAt:    m.FirstToppedUpAt,
		GiftZone:           m.GiftZone,
		DepartureDate:      m.DepartureDate,
		ReturnDate:         m.ReturnDate,
		Language:           m.Language,
		TravelPartnerName:  m.TravelPartnerName,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

// FromEntity converts domain entity to GORM model
func FromEntity(entity *entities.Traveler) *TravelerModel {
	model := &TravelerModel{
		Email:              entity.Email,
		ExternalTripID:     entity.ExternalTripID,
		TravelerCreatedAt:  entity.TravelerCreatedAt,
		InvitationSentAt:   entity.InvitationSentAt,
		LoggedInAt:         entity.LoggedInAt,
		EsimInstalledAt:    entity.EsimInstalledAt,
		DataUsageStartedAt: entity.DataUsageStartedAt,
		FirstToppedUpAt:    entity.FirstToppedUpAt,
		GiftZone:           entity.GiftZone,
		DepartureDate:      entity.DepartureDate,
		ReturnDate:         entity.ReturnDate,
		Language:           entity.Language,
		TravelPartnerName:  entity.TravelPartnerName,
	}

	if entity.ID > 0 {
		model.ID = entity.ID
	}

	return model
}
