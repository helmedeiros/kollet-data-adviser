package repositories

import (
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
)

// TrafficData represents traffic volume data point
type TrafficData struct {
	Period string
	Count  int
}

// TimingStats represents timing statistics between stages
type TimingStats struct {
	Avg    float64
	Median float64
	P75    float64
	P95    float64
}

// SegmentData represents segment breakdown data
type SegmentData struct {
	Dimension string
	Secondary *string
	Total     int
	LoggedIn  int
	Installed int
	Activated int
}

// MarketPerformance represents market performance data
type MarketPerformance struct {
	GiftZone  string
	Total     int
	Installed int
	Activated int
}

// UserBehaviorStats represents user behavior statistics
type UserBehaviorStats struct {
	TotalUsers   int
	RepeatUsers  int
	OneTimeUsers int
}

// AnalyticsRepository defines the interface for analytics queries
type AnalyticsRepository interface {
	GetTrafficByPeriod(start, end time.Time, groupBy string) ([]TrafficData, error)
	GetFunnelCounts(start, end *time.Time, giftZone, language *string) (map[valueobjects.FunnelStage]int, error)
	GetStageTimingStats(fromStage, toStage string, start, end *time.Time) (*TimingStats, error)
	GetSegmentBreakdown(dimension string, start, end *time.Time, secondaryDimension *string) ([]SegmentData, error)
	GetMarketPerformance(start, end *time.Time, limit int) ([]MarketPerformance, error)
	GetUserBehaviorStats(start, end *time.Time) (*UserBehaviorStats, error)
	GetDropOffPoints(thresholdPercent float64, start, end *time.Time) ([]struct {
		FromStage string
		ToStage   string
		DropOff   float64
	}, error)
	GetGiftZones() ([]string, error)
	GetLanguages() ([]string, error)
}
