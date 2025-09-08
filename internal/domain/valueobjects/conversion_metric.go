package valueobjects

import "fmt"

// ConversionMetric represents a conversion rate calculation
type ConversionMetric struct {
	Numerator   int
	Denominator int
	Rate        float64
	Percentage  float64
}

// NewConversionMetric calculates conversion metric
func NewConversionMetric(numerator, denominator int) *ConversionMetric {
	if denominator == 0 {
		return &ConversionMetric{
			Numerator:   0,
			Denominator: 0,
			Rate:        0.0,
			Percentage:  0.0,
		}
	}

	rate := float64(numerator) / float64(denominator)
	percentage := rate * 100

	return &ConversionMetric{
		Numerator:   numerator,
		Denominator: denominator,
		Rate:        rate,
		Percentage:  percentage,
	}
}

// FormatPercentage returns formatted percentage string
func (m *ConversionMetric) FormatPercentage(decimals int) string {
	format := fmt.Sprintf("%%.%df%%%%", decimals)
	return fmt.Sprintf(format, m.Percentage)
}

// FormatRatio returns formatted ratio string
func (m *ConversionMetric) FormatRatio() string {
	return fmt.Sprintf("%d/%d", m.Numerator, m.Denominator)
}

// DropOffMetric represents drop-off between stages
type DropOffMetric struct {
	FromStage      string
	ToStage        string
	Started        int
	Completed      int
	Dropped        int
	ConversionRate float64
	DropOffRate    float64
}

// NewDropOffMetric calculates drop-off metric
func NewDropOffMetric(fromStage, toStage string, started, completed int) *DropOffMetric {
	if started == 0 {
		return &DropOffMetric{
			FromStage:      fromStage,
			ToStage:        toStage,
			Started:        0,
			Completed:      0,
			Dropped:        0,
			ConversionRate: 0.0,
			DropOffRate:    0.0,
		}
	}

	dropped := started - completed
	conversionRate := (float64(completed) / float64(started)) * 100
	dropOffRate := (float64(dropped) / float64(started)) * 100

	return &DropOffMetric{
		FromStage:      fromStage,
		ToStage:        toStage,
		Started:        started,
		Completed:      completed,
		Dropped:        dropped,
		ConversionRate: conversionRate,
		DropOffRate:    dropOffRate,
	}
}

// FormatConversion returns formatted conversion rate
func (m *DropOffMetric) FormatConversion(decimals int) string {
	format := fmt.Sprintf("%%.%df%%%%", decimals)
	return fmt.Sprintf(format, m.ConversionRate)
}

// FormatDropOff returns formatted drop-off rate
func (m *DropOffMetric) FormatDropOff(decimals int) string {
	format := fmt.Sprintf("%%.%df%%%%", decimals)
	return fmt.Sprintf(format, m.DropOffRate)
}
