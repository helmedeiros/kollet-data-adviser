package services

import (
	"github.com/helio/kollet-data-extractor/internal/domain/entities"
	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
)

// FunnelAnalyzer provides funnel analysis capabilities
type FunnelAnalyzer struct{}

// NewFunnelAnalyzer creates a new funnel analyzer
func NewFunnelAnalyzer() *FunnelAnalyzer {
	return &FunnelAnalyzer{}
}

// AnalyzeFunnel analyzes conversion funnel from travelers
func (a *FunnelAnalyzer) AnalyzeFunnel(travelers []*entities.Traveler) *entities.ConversionFunnel {
	if len(travelers) == 0 {
		emptyCounts := make(map[valueobjects.FunnelStage]int)
		for _, stage := range valueobjects.OrderedStages() {
			emptyCounts[stage] = 0
		}
		return entities.NewConversionFunnel(0, emptyCounts)
	}

	total := len(travelers)

	// Count travelers at each stage
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   total, // All travelers are created
		valueobjects.StageInvited:   countStage(travelers, "invited"),
		valueobjects.StageLoggedIn:  countStage(travelers, "logged_in"),
		valueobjects.StageInstalled: countStage(travelers, "installed"),
		valueobjects.StageActivated: countStage(travelers, "activated"),
		valueobjects.StageToppedUp:  countStage(travelers, "topped_up"),
	}

	return entities.NewConversionFunnel(total, stageCounts)
}

// IdentifyBottlenecks identifies funnel bottlenecks above threshold
func (a *FunnelAnalyzer) IdentifyBottlenecks(funnel *entities.ConversionFunnel, thresholdPercent float64) []*valueobjects.DropOffMetric {
	var bottlenecks []*valueobjects.DropOffMetric

	for _, dropOff := range funnel.DropOffs {
		if dropOff.DropOffRate >= thresholdPercent {
			bottlenecks = append(bottlenecks, dropOff)
		}
	}

	// Sort by drop-off rate descending
	for i := 0; i < len(bottlenecks)-1; i++ {
		for j := i + 1; j < len(bottlenecks); j++ {
			if bottlenecks[i].DropOffRate < bottlenecks[j].DropOffRate {
				bottlenecks[i], bottlenecks[j] = bottlenecks[j], bottlenecks[i]
			}
		}
	}

	return bottlenecks
}

func countStage(travelers []*entities.Traveler, stage string) int {
	count := 0
	for _, t := range travelers {
		if t.HasReachedStage(stage) {
			count++
		}
	}
	return count
}
