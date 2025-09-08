package repositories

import (
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
)

// TravelerRepository defines the interface for traveler data access
type TravelerRepository interface {
	Save(traveler *entities.Traveler) error
	SaveMany(travelers []*entities.Traveler) error
	FindByID(id uint) (*entities.Traveler, error)
	FindByEmail(email string) (*entities.Traveler, error)
	FindAll(limit, offset int) ([]*entities.Traveler, error)
	FindByDateRange(start, end time.Time, limit int) ([]*entities.Traveler, error)
	FindByGiftZone(giftZone string, limit int) ([]*entities.Traveler, error)
	FindByLanguage(language string, limit int) ([]*entities.Traveler, error)
	Count() (int64, error)
	DeleteAll() error
}
