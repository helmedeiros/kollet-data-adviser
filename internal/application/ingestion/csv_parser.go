package ingestion

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"github.com/helio/kollet-data-extractor/internal/domain/entities"
)

// CSVParser parses CSV files into travelers
type CSVParser struct{}

// NewCSVParser creates a new CSV parser
func NewCSVParser() *CSVParser {
	return &CSVParser{}
}

// ParseFile parses a CSV file
func (p *CSVParser) ParseFile(filePath string) ([]*entities.Traveler, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	// Skip header
	records = records[1:]

	travelers := make([]*entities.Traveler, 0, len(records))
	for i, record := range records {
		traveler, err := p.parseRow(record)
		if err != nil {
			fmt.Printf("Warning: skipping row %d: %v\n", i+2, err)
			continue
		}
		travelers = append(travelers, traveler)
	}

	return travelers, nil
}

func (p *CSVParser) parseRow(record []string) (*entities.Traveler, error) {
	if len(record) < 13 {
		return nil, fmt.Errorf("insufficient columns")
	}

	traveler := &entities.Traveler{
		Email:             record[11],
		TravelPartnerName: record[12],
	}

	// Parse timestamps
	if t, err := parseDateTime(record[0]); err == nil {
		traveler.TravelerCreatedAt = t
	} else {
		return nil, fmt.Errorf("invalid TravelerCreatedAt: %w", err)
	}

	traveler.InvitationSentAt = parseDateTimePtr(record[1])
	traveler.LoggedInAt = parseDateTimePtr(record[2])
	traveler.EsimInstalledAt = parseDateTimePtr(record[3])
	traveler.DataUsageStartedAt = parseDateTimePtr(record[4])
	traveler.GiftZone = parseStringPtr(record[5])
	traveler.DepartureDate = parseDateTimePtr(record[6])
	traveler.ReturnDate = parseDateTimePtr(record[7])
	traveler.FirstToppedUpAt = parseDateTimePtr(record[8])
	traveler.Language = parseStringPtr(record[9])
	traveler.ExternalTripID = parseStringPtr(record[10])

	return traveler, nil
}

func parseDateTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("empty datetime")
	}

	formats := []string{
		"2/1/2006, 3:04 PM",
		"02/01/2006, 15:04 PM",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse: %s", s)
}

func parseDateTimePtr(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := parseDateTime(s)
	if err != nil {
		return nil
	}
	return &t
}

func parseStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
