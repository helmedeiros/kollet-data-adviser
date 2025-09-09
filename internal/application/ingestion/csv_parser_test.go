package ingestion

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCSVParser_ParseFile(t *testing.T) {
	// Create a temporary CSV file for testing
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "test.csv")

	csvContent := `Traveler Created At,Invitation Sent At,Logged In At,Esim Installed At,Data Usage Started At,Gift Zone,Departure Date,Return Date,First Topped Up At,Language,External Trip ID,Email,Travel Partner Name
"20/10/2025, 12:45 PM",,"20/10/2025, 12:42 PM",,,Portugal,"23/10/2025, 12:45 PM",,,es,,test@example.com,TravelCo
"20/10/2025, 11:30 AM",,"20/10/2025, 11:28 AM","20/10/2025, 11:35 AM",,Italy,"20/10/2025, 11:30 AM",,,en,,test2@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	travelers, err := parser.ParseFile(csvPath)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	if len(travelers) != 2 {
		t.Errorf("ParseFile() got %d travelers, want 2", len(travelers))
	}

	// Test first traveler
	if travelers[0].Email != "test@example.com" {
		t.Errorf("First traveler email = %s, want test@example.com", travelers[0].Email)
	}

	if travelers[0].GiftZone == nil || *travelers[0].GiftZone != "Portugal" {
		t.Errorf("First traveler gift zone = %v, want Portugal", travelers[0].GiftZone)
	}

	// Test second traveler
	if travelers[1].Email != "test2@example.com" {
		t.Errorf("Second traveler email = %s, want test2@example.com", travelers[1].Email)
	}

	if travelers[1].EsimInstalledAt == nil {
		t.Error("Second traveler should have installation timestamp")
	}
}

func TestCSVParser_ParseFile_InvalidFile(t *testing.T) {
	parser := NewCSVParser()
	_, err := parser.ParseFile("nonexistent.csv")
	if err == nil {
		t.Error("ParseFile() expected error for nonexistent file, got nil")
	}
}

func TestCSVParser_ParseFile_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "empty.csv")

	err := os.WriteFile(csvPath, []byte(""), 0644)
	if err != nil {
		t.Fatalf("Failed to create empty CSV: %v", err)
	}

	parser := NewCSVParser()
	_, err = parser.ParseFile(csvPath)
	if err == nil {
		t.Error("ParseFile() expected error for empty file, got nil")
	}
}

func TestCSVParser_ParseFile_MissingFields(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "missing_fields.csv")

	// CSV with missing required fields
	csvContent := `Traveler Created At,Email,Travel Partner Name
"20/10/2025, 12:45 PM",test@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	_, err = parser.ParseFile(csvPath)
	// Should handle missing fields gracefully
	if err != nil {
		t.Fatalf("ParseFile() error = %v, expected to handle missing fields", err)
	}
}

func TestCSVParser_ParseFile_InvalidDates(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "invalid_dates.csv")

	csvContent := `Traveler Created At,Invitation Sent At,Logged In At,Esim Installed At,Data Usage Started At,Gift Zone,Departure Date,Return Date,First Topped Up At,Language,External Trip ID,Email,Travel Partner Name
"invalid-date",,"20/10/2025, 12:42 PM",,,Portugal,"23/10/2025, 12:45 PM",,,es,,test@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	_, err = parser.ParseFile(csvPath)
	// Should skip rows with invalid dates
	if err != nil {
		t.Fatalf("ParseFile() error = %v, expected to skip invalid rows", err)
	}
}

func TestCSVParser_ParseFile_EmptyRows(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "empty_rows.csv")

	csvContent := `Traveler Created At,Invitation Sent At,Logged In At,Esim Installed At,Data Usage Started At,Gift Zone,Departure Date,Return Date,First Topped Up At,Language,External Trip ID,Email,Travel Partner Name
"20/10/2025, 12:45 PM",,"20/10/2025, 12:42 PM",,,Portugal,"23/10/2025, 12:45 PM",,,es,,test@example.com,TravelCo
,,,,,,,,,,,,
"20/10/2025, 11:30 AM",,"20/10/2025, 11:28 AM","20/10/2025, 11:35 AM","20/10/2025, 11:32 AM",Italy,"20/10/2025, 11:30 AM",,,en,,test2@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	travelers, err := parser.ParseFile(csvPath)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	// Should skip empty rows
	if len(travelers) != 2 {
		t.Errorf("ParseFile() returned %d travelers, want 2 (empty row should be skipped)", len(travelers))
	}
}

func TestCSVParser_ParseFile_AlternativeDateFormat(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "alt_format.csv")

	// Test with the alternative date format
	csvContent := `Traveler Created At,Invitation Sent At,Logged In At,Esim Installed At,Data Usage Started At,Gift Zone,Departure Date,Return Date,First Topped Up At,Language,External Trip ID,Email,Travel Partner Name
"01/10/2025, 09:30 AM",,"01/10/2025, 09:28 AM",,,Portugal,"05/10/2025, 09:30 AM",,,es,,test@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	travelers, err := parser.ParseFile(csvPath)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	if len(travelers) != 1 {
		t.Errorf("ParseFile() returned %d travelers, want 1", len(travelers))
	}

	if travelers[0].TravelerCreatedAt.IsZero() {
		t.Error("Failed to parse alternative date format")
	}
}

func TestCSVParser_ParseFile_MixedEmptyAndValidData(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "mixed.csv")

	// Columns: 0=TravelerCreatedAt, 1=InvitationSentAt, 2=LoggedInAt, 3=EsimInstalledAt, 4=DataUsageStartedAt,
	//          5=GiftZone, 6=DepartureDate, 7=ReturnDate, 8=FirstToppedUpAt, 9=Language, 10=ExternalTripID, 11=Email, 12=TravelPartnerName
	csvContent := `Traveler Created At,Invitation Sent At,Logged In At,Esim Installed At,Data Usage Started At,Gift Zone,Departure Date,Return Date,First Topped Up At,Language,External Trip ID,Email,Travel Partner Name
"20/10/2025, 12:45 PM",,"20/10/2025, 12:42 PM",,,,,,,es,trip123,test@example.com,TravelCo`

	err := os.WriteFile(csvPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	parser := NewCSVParser()
	travelers, err := parser.ParseFile(csvPath)
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	if len(travelers) != 1 {
		t.Errorf("ParseFile() returned %d travelers, want 1", len(travelers))
	}

	// Verify optional fields are handled correctly
	traveler := travelers[0]
	if traveler.GiftZone != nil {
		t.Error("Expected GiftZone to be nil for empty value")
	}
	if traveler.FirstToppedUpAt != nil {
		t.Error("Expected FirstToppedUpAt to be nil for empty value")
	}
	if traveler.Language == nil || *traveler.Language != "es" {
		t.Errorf("Language = %v, want es", traveler.Language)
	}
	if traveler.ExternalTripID == nil || *traveler.ExternalTripID != "trip123" {
		t.Errorf("ExternalTripID = %v, want trip123", traveler.ExternalTripID)
	}
}
