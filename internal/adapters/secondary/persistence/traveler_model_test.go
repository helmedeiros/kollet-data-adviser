package persistence

import (
	"testing"
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
)

func TestTravelerModel_ToEntity(t *testing.T) {
	now := time.Now()
	email := "test@example.com"
	giftZone := "Italy"

	model := &TravelerModel{
		Email:             email,
		GiftZone:          &giftZone,
		TravelerCreatedAt: now,
		LoggedInAt:        &now,
	}
	model.ID = 1

	entity := model.ToEntity()

	if entity.ID != 1 {
		t.Errorf("ToEntity() ID = %d, want 1", entity.ID)
	}

	if entity.Email != email {
		t.Errorf("ToEntity() Email = %s, want %s", entity.Email, email)
	}

	if entity.GiftZone == nil || *entity.GiftZone != giftZone {
		t.Errorf("ToEntity() GiftZone = %v, want %s", entity.GiftZone, giftZone)
	}
}

func TestFromEntity(t *testing.T) {
	now := time.Now()
	giftZone := "Spain"

	entity := &entities.Traveler{
		ID:                1,
		Email:             "test@example.com",
		TravelerCreatedAt: now,
		GiftZone:          &giftZone,
		LoggedInAt:        &now,
		TravelPartnerName: "TravelCo",
	}

	model := FromEntity(entity)

	if model.ID != 1 {
		t.Errorf("FromEntity() ID = %d, want 1", model.ID)
	}

	if model.Email != entity.Email {
		t.Errorf("FromEntity() Email = %s, want %s", model.Email, entity.Email)
	}

	if model.GiftZone == nil || *model.GiftZone != giftZone {
		t.Errorf("FromEntity() GiftZone = %v, want %s", model.GiftZone, giftZone)
	}

	if model.TravelPartnerName != "TravelCo" {
		t.Errorf("FromEntity() TravelPartnerName = %s, want TravelCo", model.TravelPartnerName)
	}
}
