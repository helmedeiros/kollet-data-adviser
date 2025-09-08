package valueobjects

import (
	"testing"
)

func TestNewConversionMetric(t *testing.T) {
	tests := []struct {
		name        string
		numerator   int
		denominator int
		wantRate    float64
		wantPercent float64
	}{
		{
			name:        "50% conversion",
			numerator:   50,
			denominator: 100,
			wantRate:    0.5,
			wantPercent: 50.0,
		},
		{
			name:        "100% conversion",
			numerator:   100,
			denominator: 100,
			wantRate:    1.0,
			wantPercent: 100.0,
		},
		{
			name:        "zero denominator",
			numerator:   10,
			denominator: 0,
			wantRate:    0.0,
			wantPercent: 0.0,
		},
		{
			name:        "25% conversion",
			numerator:   25,
			denominator: 100,
			wantRate:    0.25,
			wantPercent: 25.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric := NewConversionMetric(tt.numerator, tt.denominator)
			if metric.Rate != tt.wantRate {
				t.Errorf("Rate = %v, want %v", metric.Rate, tt.wantRate)
			}
			if metric.Percentage != tt.wantPercent {
				t.Errorf("Percentage = %v, want %v", metric.Percentage, tt.wantPercent)
			}
		})
	}
}

func TestConversionMetric_FormatPercentage(t *testing.T) {
	metric := NewConversionMetric(50, 100)
	got := metric.FormatPercentage(2)
	want := "50.00%"
	if got != want {
		t.Errorf("FormatPercentage() = %v, want %v", got, want)
	}
}

func TestNewDropOffMetric(t *testing.T) {
	metric := NewDropOffMetric("login", "install", 100, 70)

	if metric.Started != 100 {
		t.Errorf("Started = %d, want 100", metric.Started)
	}
	if metric.Completed != 70 {
		t.Errorf("Completed = %d, want 70", metric.Completed)
	}
	if metric.Dropped != 30 {
		t.Errorf("Dropped = %d, want 30", metric.Dropped)
	}
	if metric.ConversionRate != 70.0 {
		t.Errorf("ConversionRate = %f, want 70.0", metric.ConversionRate)
	}
	if metric.DropOffRate != 30.0 {
		t.Errorf("DropOffRate = %f, want 30.0", metric.DropOffRate)
	}
}

func TestConversionMetric_FormatRatio(t *testing.T) {
	metric := NewConversionMetric(75, 100)
	got := metric.FormatRatio()
	want := "75/100"

	if got != want {
		t.Errorf("FormatRatio() = %s, want %s", got, want)
	}
}

func TestDropOffMetric_FormatConversion(t *testing.T) {
	metric := NewDropOffMetric("login", "install", 100, 75)
	got := metric.FormatConversion(2)
	want := "75.00%"

	if got != want {
		t.Errorf("FormatConversion() = %s, want %s", got, want)
	}
}

func TestDropOffMetric_FormatDropOff(t *testing.T) {
	metric := NewDropOffMetric("login", "install", 100, 75)
	got := metric.FormatDropOff(2)
	want := "25.00%"

	if got != want {
		t.Errorf("FormatDropOff() = %s, want %s", got, want)
	}
}

func TestNewDropOffMetric_ZeroStarted(t *testing.T) {
	// Test edge case where started count is zero
	metric := NewDropOffMetric("stage1", "stage2", 0, 0)

	if metric.Started != 0 {
		t.Errorf("Started = %d, want 0", metric.Started)
	}
	if metric.Completed != 0 {
		t.Errorf("Completed = %d, want 0", metric.Completed)
	}
	if metric.Dropped != 0 {
		t.Errorf("Dropped = %d, want 0", metric.Dropped)
	}
	if metric.ConversionRate != 0.0 {
		t.Errorf("ConversionRate = %f, want 0.0", metric.ConversionRate)
	}
	if metric.DropOffRate != 0.0 {
		t.Errorf("DropOffRate = %f, want 0.0", metric.DropOffRate)
	}
}
