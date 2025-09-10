package persistence

import (
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
	"github.com/helio/kollet-data-extractor/internal/domain/repositories"
	"gorm.io/gorm"
)

type gormTravelerRepository struct {
	db *gorm.DB
}

// NewGormTravelerRepository creates a new GORM traveler repository
func NewGormTravelerRepository(db *gorm.DB) repositories.TravelerRepository {
	return &gormTravelerRepository{db: db}
}

func (r *gormTravelerRepository) Save(traveler *entities.Traveler) error {
	model := FromEntity(traveler)
	if err := r.db.Save(model).Error; err != nil {
		return err
	}
	// Update the entity with the generated ID
	traveler.ID = model.ID
	return nil
}

func (r *gormTravelerRepository) SaveMany(travelers []*entities.Traveler) error {
	models := make([]*TravelerModel, len(travelers))
	for i, t := range travelers {
		models[i] = FromEntity(t)
	}
	return r.db.CreateInBatches(models, 100).Error
}

func (r *gormTravelerRepository) FindByID(id uint) (*entities.Traveler, error) {
	var model TravelerModel
	if err := r.db.First(&model, id).Error; err != nil {
		return nil, err
	}
	return model.ToEntity(), nil
}

func (r *gormTravelerRepository) FindByEmail(email string) (*entities.Traveler, error) {
	var model TravelerModel
	if err := r.db.Where("email = ?", email).First(&model).Error; err != nil {
		return nil, err
	}
	return model.ToEntity(), nil
}

func (r *gormTravelerRepository) FindAll(limit, offset int) ([]*entities.Traveler, error) {
	var models []TravelerModel
	query := r.db.Order("traveler_created_at desc")

	if offset > 0 {
		query = query.Offset(offset)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	travelers := make([]*entities.Traveler, len(models))
	for i, m := range models {
		travelers[i] = m.ToEntity()
	}
	return travelers, nil
}

func (r *gormTravelerRepository) FindByDateRange(start, end time.Time, limit int) ([]*entities.Traveler, error) {
	var models []TravelerModel
	query := r.db.Where("traveler_created_at BETWEEN ? AND ?", start, end).
		Order("traveler_created_at desc")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	travelers := make([]*entities.Traveler, len(models))
	for i, m := range models {
		travelers[i] = m.ToEntity()
	}
	return travelers, nil
}

func (r *gormTravelerRepository) FindByGiftZone(giftZone string, limit int) ([]*entities.Traveler, error) {
	var models []TravelerModel
	query := r.db.Where("gift_zone = ?", giftZone).Order("traveler_created_at desc")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	travelers := make([]*entities.Traveler, len(models))
	for i, m := range models {
		travelers[i] = m.ToEntity()
	}
	return travelers, nil
}

func (r *gormTravelerRepository) FindByLanguage(language string, limit int) ([]*entities.Traveler, error) {
	var models []TravelerModel
	query := r.db.Where("language = ?", language).Order("traveler_created_at desc")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	travelers := make([]*entities.Traveler, len(models))
	for i, m := range models {
		travelers[i] = m.ToEntity()
	}
	return travelers, nil
}

func (r *gormTravelerRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&TravelerModel{}).Count(&count).Error
	return count, err
}

func (r *gormTravelerRepository) DeleteAll() error {
	return r.db.Exec("DELETE FROM travelers").Error
}
