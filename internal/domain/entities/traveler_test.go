package entities

import (
	"testing"
	"time"
)

func TestTraveler_IsRepeatUser(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name            string
		firstToppedUpAt *time.Time
		want            bool
	}{
		{
			name:            "repeat user",
			firstToppedUpAt: &now,
			want:            true,
		},
		{
			name:            "one-time user",
			firstToppedUpAt: nil,
			want:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			traveler := &Traveler{
				FirstToppedUpAt: tt.firstToppedUpAt,
			}
			if got := traveler.IsRepeatUser(); got != tt.want {
				t.Errorf("IsRepeatUser() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraveler_TimeToInstallMinutes(t *testing.T) {
	created := time.Date(2025, 10, 20, 10, 0, 0, 0, time.UTC)
	installed := time.Date(2025, 10, 20, 10, 30, 0, 0, time.UTC)

	traveler := &Traveler{
		TravelerCreatedAt: created,
		EsimInstalledAt:   &installed,
	}

	got := traveler.TimeToInstallMinutes()
	if got == nil {
		t.Fatal("TimeToInstallMinutes() returned nil")
	}

	want := 30.0
	if *got != want {
		t.Errorf("TimeToInstallMinutes() = %v, want %v", *got, want)
	}

	// Test nil case
	traveler.EsimInstalledAt = nil
	if got := traveler.TimeToInstallMinutes(); got != nil {
		t.Errorf("TimeToInstallMinutes() with nil install = %v, want nil", got)
	}
}

func TestTraveler_HasReachedStage(t *testing.T) {
	now := time.Now()

	traveler := &Traveler{
		TravelerCreatedAt: now,
		InvitationSentAt:  &now,
		LoggedInAt:        &now,
		EsimInstalledAt:   &now,
	}

	tests := []struct {
		stage string
		want  bool
	}{
		{"created", true},
		{"invited", true},
		{"logged_in", true},
		{"installed", true},
		{"activated", false},
		{"topped_up", false},
		{"invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.stage, func(t *testing.T) {
			if got := traveler.HasReachedStage(tt.stage); got != tt.want {
				t.Errorf("HasReachedStage(%s) = %v, want %v", tt.stage, got, tt.want)
			}
		})
	}
}

func TestTraveler_ReachedLogin(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name       string
		loggedInAt *time.Time
		want       bool
	}{
		{"logged in", &now, true},
		{"not logged in", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			traveler := &Traveler{
				TravelerCreatedAt: now,
				LoggedInAt:        tt.loggedInAt,
			}
			if got := traveler.ReachedLogin(); got != tt.want {
				t.Errorf("ReachedLogin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraveler_ReachedInstallation(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name            string
		esimInstalledAt *time.Time
		want            bool
	}{
		{"installed", &now, true},
		{"not installed", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			traveler := &Traveler{
				TravelerCreatedAt: now,
				EsimInstalledAt:   tt.esimInstalledAt,
			}
			if got := traveler.ReachedInstallation(); got != tt.want {
				t.Errorf("ReachedInstallation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraveler_ReachedActivation(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name               string
		dataUsageStartedAt *time.Time
		want               bool
	}{
		{"activated", &now, true},
		{"not activated", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			traveler := &Traveler{
				TravelerCreatedAt:  now,
				DataUsageStartedAt: tt.dataUsageStartedAt,
			}
			if got := traveler.ReachedActivation(); got != tt.want {
				t.Errorf("ReachedActivation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTraveler_TimeToLoginMinutes(t *testing.T) {
	created := time.Date(2025, 10, 20, 10, 0, 0, 0, time.UTC)
	loggedIn := time.Date(2025, 10, 20, 10, 15, 0, 0, time.UTC)

	traveler := &Traveler{
		TravelerCreatedAt: created,
		LoggedInAt:        &loggedIn,
	}

	got := traveler.TimeToLoginMinutes()
	if got == nil {
		t.Fatal("TimeToLoginMinutes() returned nil")
	}

	want := 15.0
	if *got != want {
		t.Errorf("TimeToLoginMinutes() = %v, want %v", *got, want)
	}

	// Test nil case
	traveler.LoggedInAt = nil
	if got := traveler.TimeToLoginMinutes(); got != nil {
		t.Errorf("TimeToLoginMinutes() with nil login = %v, want nil", got)
	}
}

func TestTraveler_TimeToActivateMinutes(t *testing.T) {
	created := time.Date(2025, 10, 20, 10, 0, 0, 0, time.UTC)
	activated := time.Date(2025, 10, 20, 11, 0, 0, 0, time.UTC)

	traveler := &Traveler{
		TravelerCreatedAt:  created,
		DataUsageStartedAt: &activated,
	}

	got := traveler.TimeToActivateMinutes()
	if got == nil {
		t.Fatal("TimeToActivateMinutes() returned nil")
	}

	want := 60.0
	if *got != want {
		t.Errorf("TimeToActivateMinutes() = %v, want %v", *got, want)
	}

	// Test nil case
	traveler.DataUsageStartedAt = nil
	if got := traveler.TimeToActivateMinutes(); got != nil {
		t.Errorf("TimeToActivateMinutes() with nil activation = %v, want nil", got)
	}
}

func TestTraveler_TimeToTopUpMinutes(t *testing.T) {
	created := time.Date(2025, 10, 20, 10, 0, 0, 0, time.UTC)
	toppedUp := time.Date(2025, 10, 20, 12, 30, 0, 0, time.UTC)

	traveler := &Traveler{
		TravelerCreatedAt: created,
		FirstToppedUpAt:   &toppedUp,
	}

	got := traveler.TimeToTopUpMinutes()
	if got == nil {
		t.Fatal("TimeToTopUpMinutes() returned nil")
	}

	want := 150.0
	if *got != want {
		t.Errorf("TimeToTopUpMinutes() = %v, want %v", *got, want)
	}

	// Test nil case
	traveler.FirstToppedUpAt = nil
	if got := traveler.TimeToTopUpMinutes(); got != nil {
		t.Errorf("TimeToTopUpMinutes() with nil top-up = %v, want nil", got)
	}
}

func TestTraveler_TripDurationDays(t *testing.T) {
	departure := time.Date(2025, 10, 20, 10, 0, 0, 0, time.UTC)
	returnDate := time.Date(2025, 10, 27, 10, 0, 0, 0, time.UTC)

	traveler := &Traveler{
		TravelerCreatedAt: time.Now(),
		DepartureDate:     &departure,
		ReturnDate:        &returnDate,
	}

	got := traveler.TripDurationDays()
	if got == nil {
		t.Fatal("TripDurationDays() returned nil")
	}

	want := 7
	if *got != want {
		t.Errorf("TripDurationDays() = %v, want %v", *got, want)
	}

	// Test nil cases
	traveler.ReturnDate = nil
	if got := traveler.TripDurationDays(); got != nil {
		t.Errorf("TripDurationDays() with nil return = %v, want nil", got)
	}

	traveler.DepartureDate = nil
	traveler.ReturnDate = &returnDate
	if got := traveler.TripDurationDays(); got != nil {
		t.Errorf("TripDurationDays() with nil departure = %v, want nil", got)
	}
}
