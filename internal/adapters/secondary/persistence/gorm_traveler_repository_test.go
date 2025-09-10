package persistence

import (
	"testing"
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&TravelerModel{})
	if err != nil {
		t.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}

func TestGormTravelerRepository_Save(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Italy"
	traveler := &entities.Traveler{
		Email:             "test@example.com",
		TravelerCreatedAt: now,
		GiftZone:          &giftZone,
		TravelPartnerName: "TravelCo",
	}

	err := repo.Save(traveler)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if traveler.ID == 0 {
		t.Error("Save() did not set ID")
	}
}

func TestGormTravelerRepository_SaveMany(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Spain"
	travelers := []*entities.Traveler{
		{
			Email:             "test1@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "test2@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
	}

	err := repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	count, err := repo.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}

	if count != int64(2) {
		t.Errorf("Count() = %d, want 2", count)
	}
}

func TestGormTravelerRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Portugal"
	traveler := &entities.Traveler{
		Email:             "test@example.com",
		TravelerCreatedAt: now,
		GiftZone:          &giftZone,
		TravelPartnerName: "TravelCo",
	}

	err := repo.Save(traveler)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByID(traveler.ID)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if found.Email != traveler.Email {
		t.Errorf("FindByID() email = %s, want %s", found.Email, traveler.Email)
	}
}

func TestGormTravelerRepository_FindByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "France"
	email := "unique@example.com"
	traveler := &entities.Traveler{
		Email:             email,
		TravelerCreatedAt: now,
		GiftZone:          &giftZone,
		TravelPartnerName: "TravelCo",
	}

	err := repo.Save(traveler)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	found, err := repo.FindByEmail(email)
	if err != nil {
		t.Fatalf("FindByEmail() error = %v", err)
	}

	if found.ID != traveler.ID {
		t.Errorf("FindByEmail() ID = %d, want %d", found.ID, traveler.ID)
	}
}

func TestGormTravelerRepository_FindAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Germany"
	travelers := []*entities.Traveler{
		{
			Email:             "test1@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "test2@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "test3@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
	}

	err := repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	all, err := repo.FindAll(0, 0)
	if err != nil {
		t.Fatalf("FindAll() error = %v", err)
	}

	if len(all) != 3 {
		t.Errorf("FindAll() returned %d travelers, want 3", len(all))
	}
}

func TestGormTravelerRepository_FindByDateRange(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)
	tomorrow := now.Add(24 * time.Hour)
	giftZone := "Netherlands"

	travelers := []*entities.Traveler{
		{
			Email:             "old@example.com",
			TravelerCreatedAt: yesterday,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "current@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
	}

	err := repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	found, err := repo.FindByDateRange(yesterday.Add(-1*time.Hour), tomorrow, 0)
	if err != nil {
		t.Fatalf("FindByDateRange() error = %v", err)
	}

	if len(found) != 2 {
		t.Errorf("FindByDateRange() returned %d travelers, want 2", len(found))
	}

	// Test narrower range
	found, err = repo.FindByDateRange(now.Add(-1*time.Hour), tomorrow, 0)
	if err != nil {
		t.Fatalf("FindByDateRange() error = %v", err)
	}

	if len(found) != 1 {
		t.Errorf("FindByDateRange() with narrow range returned %d travelers, want 1", len(found))
	}
}

func TestGormTravelerRepository_FindByGiftZone(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	italy := "Italy"
	spain := "Spain"

	travelers := []*entities.Traveler{
		{
			Email:             "italy1@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &italy,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "italy2@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &italy,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "spain@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &spain,
			TravelPartnerName: "TravelCo",
		},
	}

	err := repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	found, err := repo.FindByGiftZone("Italy", 0)
	if err != nil {
		t.Fatalf("FindByGiftZone() error = %v", err)
	}

	if len(found) != 2 {
		t.Errorf("FindByGiftZone(Italy) returned %d travelers, want 2", len(found))
	}
}

func TestGormTravelerRepository_FindByLanguage(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "France"
	en := "en"
	fr := "fr"

	travelers := []*entities.Traveler{
		{
			Email:             "en1@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			Language:          &en,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "en2@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			Language:          &en,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "fr@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			Language:          &fr,
			TravelPartnerName: "TravelCo",
		},
	}

	err := repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	found, err := repo.FindByLanguage("en", 0)
	if err != nil {
		t.Fatalf("FindByLanguage() error = %v", err)
	}

	if len(found) != 2 {
		t.Errorf("FindByLanguage(en) returned %d travelers, want 2", len(found))
	}
}

func TestGormTravelerRepository_Count(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	count, err := repo.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}

	if count != int64(0) {
		t.Errorf("Count() on empty database = %d, want 0", count)
	}

	now := time.Now()
	giftZone := "Belgium"
	travelers := []*entities.Traveler{
		{
			Email:             "test1@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
		{
			Email:             "test2@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		},
	}

	err = repo.SaveMany(travelers)
	if err != nil {
		t.Fatalf("SaveMany() error = %v", err)
	}

	count, err = repo.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}

	if count != int64(2) {
		t.Errorf("Count() = %d, want 2", count)
	}
}

func TestGormTravelerRepository_DeleteAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Austria"
	traveler := &entities.Traveler{
		Email:             "test@example.com",
		TravelerCreatedAt: now,
		GiftZone:          &giftZone,
		TravelPartnerName: "TravelCo",
	}

	err := repo.Save(traveler)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	err = repo.DeleteAll()
	if err != nil {
		t.Fatalf("DeleteAll() error = %v", err)
	}

	count, err := repo.Count()
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}

	if count != 0 {
		t.Errorf("Count() after DeleteAll() = %d, want 0", count)
	}
}

func TestGormTravelerRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	// Try to find a non-existent traveler
	_, err := repo.FindByID(99999)
	if err == nil {
		t.Error("FindByID() expected error for non-existent ID, got nil")
	}
}

func TestGormTravelerRepository_FindByEmail_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	// Try to find a non-existent email
	_, err := repo.FindByEmail("nonexistent@example.com")
	if err == nil {
		t.Error("FindByEmail() expected error for non-existent email, got nil")
	}
}

func TestGormTravelerRepository_FindAll_WithPagination(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Switzerland"

	// Create 5 travelers
	for i := 0; i < 5; i++ {
		traveler := &entities.Traveler{
			Email:             "test" + string(rune(i)) + "@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		}
		err := repo.Save(traveler)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// Test with limit
	results, err := repo.FindAll(2, 0)
	if err != nil {
		t.Fatalf("FindAll() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("FindAll(limit=2) returned %d travelers, want 2", len(results))
	}

	// Test with offset
	results, err = repo.FindAll(2, 2)
	if err != nil {
		t.Fatalf("FindAll() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("FindAll(limit=2, offset=2) returned %d travelers, want 2", len(results))
	}
}

func TestGormTravelerRepository_FindByDateRange_WithLimit(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)
	giftZone := "Denmark"

	// Create 3 travelers
	for i := 0; i < 3; i++ {
		traveler := &entities.Traveler{
			Email:             "test" + string(rune(i)) + "@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			TravelPartnerName: "TravelCo",
		}
		err := repo.Save(traveler)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// Test with limit
	results, err := repo.FindByDateRange(yesterday, now.Add(1*time.Hour), 2)
	if err != nil {
		t.Fatalf("FindByDateRange() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("FindByDateRange(limit=2) returned %d travelers, want 2", len(results))
	}
}

func TestGormTravelerRepository_FindByGiftZone_WithLimit(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	norway := "Norway"

	// Create 3 travelers
	for i := 0; i < 3; i++ {
		traveler := &entities.Traveler{
			Email:             "test" + string(rune(i)) + "@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &norway,
			TravelPartnerName: "TravelCo",
		}
		err := repo.Save(traveler)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// Test with limit
	results, err := repo.FindByGiftZone("Norway", 2)
	if err != nil {
		t.Fatalf("FindByGiftZone() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("FindByGiftZone(limit=2) returned %d travelers, want 2", len(results))
	}
}

func TestGormTravelerRepository_FindByLanguage_WithLimit(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormTravelerRepository(db)

	now := time.Now()
	giftZone := "Sweden"
	sv := "sv"

	// Create 3 travelers
	for i := 0; i < 3; i++ {
		traveler := &entities.Traveler{
			Email:             "test" + string(rune(i)) + "@example.com",
			TravelerCreatedAt: now,
			GiftZone:          &giftZone,
			Language:          &sv,
			TravelPartnerName: "TravelCo",
		}
		err := repo.Save(traveler)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	// Test with limit
	results, err := repo.FindByLanguage("sv", 2)
	if err != nil {
		t.Fatalf("FindByLanguage() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("FindByLanguage(limit=2) returned %d travelers, want 2", len(results))
	}
}
