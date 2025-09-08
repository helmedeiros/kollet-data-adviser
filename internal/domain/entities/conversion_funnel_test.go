package entities

import (
	"testing"

	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
)

func TestNewConversionFunnel(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   100,
		valueobjects.StageLoggedIn:  80,
		valueobjects.StageInstalled: 60,
		valueobjects.StageActivated: 40,
		valueobjects.StageToppedUp:  10,
	}

	funnel := NewConversionFunnel(100, stageCounts)

	if funnel.TotalTravelers != 100 {
		t.Errorf("TotalTravelers = %d, want 100", funnel.TotalTravelers)
	}

	if len(funnel.StageData) != 5 {
		t.Errorf("StageData length = %d, want 5", len(funnel.StageData))
	}

	// Test stage data calculation
	loggedInData := funnel.StageData[valueobjects.StageLoggedIn]
	if loggedInData.Count != 80 {
		t.Errorf("LoggedIn count = %d, want 80", loggedInData.Count)
	}
	if loggedInData.Percentage != 80.0 {
		t.Errorf("LoggedIn percentage = %f, want 80.0", loggedInData.Percentage)
	}
}

func TestConversionFunnel_GetStageCount(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   100,
		valueobjects.StageLoggedIn:  80,
		valueobjects.StageInstalled: 60,
	}

	funnel := NewConversionFunnel(100, stageCounts)

	tests := []struct {
		stage valueobjects.FunnelStage
		want  int
	}{
		{valueobjects.StageCreated, 100},
		{valueobjects.StageLoggedIn, 80},
		{valueobjects.StageInstalled, 60},
		{valueobjects.StageActivated, 0},
	}

	for _, tt := range tests {
		t.Run(string(tt.stage), func(t *testing.T) {
			got := funnel.GetStageCount(tt.stage)
			if got != tt.want {
				t.Errorf("GetStageCount(%s) = %d, want %d", tt.stage, got, tt.want)
			}
		})
	}
}

func TestConversionFunnel_GetConversionRate(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   100,
		valueobjects.StageLoggedIn:  80,
		valueobjects.StageInstalled: 60,
		valueobjects.StageActivated: 30,
	}

	funnel := NewConversionFunnel(100, stageCounts)

	tests := []struct {
		from valueobjects.FunnelStage
		to   valueobjects.FunnelStage
		want float64
	}{
		{valueobjects.StageLoggedIn, valueobjects.StageInstalled, 75.0},  // 60/80 = 75%
		{valueobjects.StageInstalled, valueobjects.StageActivated, 50.0}, // 30/60 = 50%
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"_to_"+string(tt.to), func(t *testing.T) {
			got := funnel.GetConversionRate(tt.from, tt.to)
			if got != tt.want {
				t.Errorf("GetConversionRate(%s, %s) = %f, want %f", tt.from, tt.to, got, tt.want)
			}
		})
	}

	// Test zero denominator
	emptyFunnel := NewConversionFunnel(0, map[valueobjects.FunnelStage]int{})
	got := emptyFunnel.GetConversionRate(valueobjects.StageCreated, valueobjects.StageLoggedIn)
	if got != 0.0 {
		t.Errorf("GetConversionRate with zero denominator = %f, want 0.0", got)
	}
}

func TestConversionFunnel_GetDropOffRate(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:   100,
		valueobjects.StageInvited:   80,
		valueobjects.StageLoggedIn:  70,
		valueobjects.StageInstalled: 60,
	}

	funnel := NewConversionFunnel(100, stageCounts)

	tests := []struct {
		from valueobjects.FunnelStage
		to   valueobjects.FunnelStage
		want float64
	}{
		{valueobjects.StageCreated, valueobjects.StageInvited, 20.0},         // (100-80)/100 = 20%
		{valueobjects.StageLoggedIn, valueobjects.StageInstalled, 14.285714}, // (70-60)/70 ≈ 14.29%
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"_to_"+string(tt.to), func(t *testing.T) {
			got := funnel.GetDropOffRate(tt.from, tt.to)
			// Use approximate comparison for floating point
			diff := got - tt.want
			if diff < 0 {
				diff = -diff
			}
			if diff > 0.001 {
				t.Errorf("GetDropOffRate(%s, %s) = %f, want %f", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestFunnelStageData_FormatPercentage(t *testing.T) {
	tests := []struct {
		percentage float64
		want       string
	}{
		{75.5, "75.50%"},
		{100.0, "100.00%"},
		{0.0, "0.00%"},
		{33.333, "33.33%"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			stageData := &FunnelStageData{
				Stage:      valueobjects.StageCreated,
				Count:      100,
				Percentage: tt.percentage,
			}
			got := stageData.FormatPercentage(2)
			if got != tt.want {
				t.Errorf("FormatPercentage() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestConversionFunnel_GetDropOffRate_NonExistentStage(t *testing.T) {
	stageCounts := map[valueobjects.FunnelStage]int{
		valueobjects.StageCreated:  100,
		valueobjects.StageLoggedIn: 80,
	}

	funnel := NewConversionFunnel(100, stageCounts)

	// Test with non-existent stage combination
	got := funnel.GetDropOffRate(valueobjects.StageCreated, valueobjects.StageActivated)
	want := 0.0

	if got != want {
		t.Errorf("GetDropOffRate(non-existent) = %f, want %f", got, want)
	}
}
