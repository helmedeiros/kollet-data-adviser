package entities

import (
	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
)

// FunnelStageData represents data for a single funnel stage
type FunnelStageData struct {
	Stage      valueobjects.FunnelStage
	Count      int
	Percentage float64
}

// FormatPercentage returns formatted percentage
func (f *FunnelStageData) FormatPercentage(decimals int) string {
	metric := valueobjects.NewConversionMetric(f.Count, f.Count)
	metric.Percentage = f.Percentage
	return metric.FormatPercentage(decimals)
}

// ConversionFunnel represents the complete conversion funnel
type ConversionFunnel struct {
	TotalTravelers int
	StageCounts    map[valueobjects.FunnelStage]int
	StageData      map[valueobjects.FunnelStage]*FunnelStageData
	DropOffs       map[string]*valueobjects.DropOffMetric
}

// NewConversionFunnel creates a funnel from stage counts
func NewConversionFunnel(totalTravelers int, stageCounts map[valueobjects.FunnelStage]int) *ConversionFunnel {
	// Calculate stage data
	stageData := make(map[valueobjects.FunnelStage]*FunnelStageData)
	for stage, count := range stageCounts {
		percentage := 0.0
		if totalTravelers > 0 {
			percentage = (float64(count) / float64(totalTravelers)) * 100
		}
		stageData[stage] = &FunnelStageData{
			Stage:      stage,
			Count:      count,
			Percentage: percentage,
		}
	}

	// Calculate drop-offs between consecutive stages
	dropOffs := make(map[string]*valueobjects.DropOffMetric)
	orderedStages := valueobjects.OrderedStages()

	for i := 0; i < len(orderedStages)-1; i++ {
		fromStage := orderedStages[i]
		toStage := orderedStages[i+1]

		started, okFrom := stageCounts[fromStage]
		completed, okTo := stageCounts[toStage]

		if okFrom && okTo {
			key := string(fromStage) + "_" + string(toStage)
			dropOffs[key] = valueobjects.NewDropOffMetric(
				string(fromStage),
				string(toStage),
				started,
				completed,
			)
		}
	}

	return &ConversionFunnel{
		TotalTravelers: totalTravelers,
		StageCounts:    stageCounts,
		StageData:      stageData,
		DropOffs:       dropOffs,
	}
}

// GetStageCount returns count for a specific stage
func (f *ConversionFunnel) GetStageCount(stage valueobjects.FunnelStage) int {
	if count, ok := f.StageCounts[stage]; ok {
		return count
	}
	return 0
}

// GetConversionRate returns conversion rate between two stages
func (f *ConversionFunnel) GetConversionRate(fromStage, toStage valueobjects.FunnelStage) float64 {
	key := string(fromStage) + "_" + string(toStage)
	if dropOff, ok := f.DropOffs[key]; ok {
		return dropOff.ConversionRate
	}
	return 0.0
}

// GetDropOffRate returns drop-off rate between two stages
func (f *ConversionFunnel) GetDropOffRate(fromStage, toStage valueobjects.FunnelStage) float64 {
	key := string(fromStage) + "_" + string(toStage)
	if dropOff, ok := f.DropOffs[key]; ok {
		return dropOff.DropOffRate
	}
	return 0.0
}
