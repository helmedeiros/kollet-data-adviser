package entities

import "time"

// Traveler represents a traveler in the e-SIM system
type Traveler struct {
	ID                 uint
	Email              string
	ExternalTripID     *string
	TravelerCreatedAt  time.Time
	InvitationSentAt   *time.Time
	LoggedInAt         *time.Time
	EsimInstalledAt    *time.Time
	DataUsageStartedAt *time.Time
	FirstToppedUpAt    *time.Time
	GiftZone           *string
	DepartureDate      *time.Time
	ReturnDate         *time.Time
	Language           *string
	TravelPartnerName  string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// IsRepeatUser checks if user has topped up
func (t *Traveler) IsRepeatUser() bool {
	return t.FirstToppedUpAt != nil
}

// ReachedLogin checks if user reached login stage
func (t *Traveler) ReachedLogin() bool {
	return t.LoggedInAt != nil
}

// ReachedInstallation checks if user reached installation stage
func (t *Traveler) ReachedInstallation() bool {
	return t.EsimInstalledAt != nil
}

// ReachedActivation checks if user reached activation stage
func (t *Traveler) ReachedActivation() bool {
	return t.DataUsageStartedAt != nil
}

// TimeToLoginMinutes returns time from creation to login in minutes
func (t *Traveler) TimeToLoginMinutes() *float64 {
	if t.LoggedInAt == nil {
		return nil
	}
	duration := t.LoggedInAt.Sub(t.TravelerCreatedAt).Minutes()
	return &duration
}

// TimeToInstallMinutes returns time from creation to installation in minutes
func (t *Traveler) TimeToInstallMinutes() *float64 {
	if t.EsimInstalledAt == nil {
		return nil
	}
	duration := t.EsimInstalledAt.Sub(t.TravelerCreatedAt).Minutes()
	return &duration
}

// TimeToActivateMinutes returns time from creation to activation in minutes
func (t *Traveler) TimeToActivateMinutes() *float64 {
	if t.DataUsageStartedAt == nil {
		return nil
	}
	duration := t.DataUsageStartedAt.Sub(t.TravelerCreatedAt).Minutes()
	return &duration
}

// TimeToTopUpMinutes returns time from creation to first top-up in minutes
func (t *Traveler) TimeToTopUpMinutes() *float64 {
	if t.FirstToppedUpAt == nil {
		return nil
	}
	duration := t.FirstToppedUpAt.Sub(t.TravelerCreatedAt).Minutes()
	return &duration
}

// TripDurationDays returns trip duration in days
func (t *Traveler) TripDurationDays() *int {
	if t.DepartureDate == nil || t.ReturnDate == nil {
		return nil
	}
	days := int(t.ReturnDate.Sub(*t.DepartureDate).Hours() / 24)
	return &days
}

// HasReachedStage checks if traveler has reached a specific stage
func (t *Traveler) HasReachedStage(stage string) bool {
	switch stage {
	case "created":
		return true
	case "invited":
		return t.InvitationSentAt != nil
	case "logged_in":
		return t.LoggedInAt != nil
	case "installed":
		return t.EsimInstalledAt != nil
	case "activated":
		return t.DataUsageStartedAt != nil
	case "topped_up":
		return t.FirstToppedUpAt != nil
	default:
		return false
	}
}
