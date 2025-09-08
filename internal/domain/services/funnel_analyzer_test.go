package services

import (
	"testing"
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
)

func TestFunnelAnalyzer_AnalyzeFunnel(t *testing.T) {
	now := time.Now()

	travelers := []*entities.Traveler{
		{
			TravelerCreatedAt:  now,
			LoggedInAt:         &now,
			EsimInstalledAt:    &now,
			DataUsageStartedAt: &now,
		},
		{
			TravelerCreatedAt: now,
			LoggedInAt:        &now,
			EsimInstalledAt:   &now,
		},
		{
			TravelerCreatedAt: now,
			LoggedInAt:        &now,
		},
		{
			TravelerCreatedAt: now,
		},
	}

	analyzer := NewFunnelAnalyzer()
	funnel := analyzer.AnalyzeFunnel(travelers)

	// Test total
	if funnel.TotalTravelers != 4 {
		t.Errorf("TotalTravelers = %d, want 4", funnel.TotalTravelers)
	}

	// Test stage counts
	tests := []struct {
		stage valueobjects.FunnelStage
		want  int
	}{
		{valueobjects.StageCreated, 4},
		{valueobjects.StageLoggedIn, 3},
		{valueobjects.StageInstalled, 2},
		{valueobjects.StageActivated, 1},
		{valueobjects.StageToppedUp, 0},
	}

	for _, tt := range tests {
		got := funnel.GetStageCount(tt.stage)
		if got != tt.want {
			t.Errorf("GetStageCount(%s) = %d, want %d", tt.stage, got, tt.want)
		}
	}
}

func TestFunnelAnalyzer_AnalyzeFunnel_Empty(t *testing.T) {
	analyzer := NewFunnelAnalyzer()
	funnel := analyzer.AnalyzeFunnel([]*entities.Traveler{})

	if funnel.TotalTravelers != 0 {
		t.Errorf("TotalTravelers = %d, want 0", funnel.TotalTravelers)
	}
}

func TestFunnelAnalyzer_IdentifyBottlenecks(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   100,
		valueobjects.StageLoggedIn:  90,
		valueobjects.StageInstalled: 60,
		valueobjects.StageActivated: 30,
		valueobjects.StageToppedUp:  5,
	}

	funnel := entities.NewConversionFunnel(100, stageCounts)
	analyzer := NewFunnelAnalyzer()

	// Test with 20% threshold
	bottlenecks := analyzer.IdentifyBottlenecks(funnel, 20.0)

	if len(bottlenecks) == 0 {
		t.Error("Expected to find bottlenecks with 20% threshold")
	}

	// Test with 90% threshold (should find fewer)
	bottlenecks90 := analyzer.IdentifyBottlenecks(funnel, 90.0)

	if len(bottlenecks90) >= len(bottlenecks) {
		t.Error("Expected fewer bottlenecks with higher threshold")
	}
}
