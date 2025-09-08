package valueobjects

// FunnelStage represents a stage in the conversion funnel
type FunnelStage string

const (
	StageCreated   FunnelStage = "created"
	StageInvited   FunnelStage = "invited"
	StageLoggedIn  FunnelStage = "logged_in"
	StageInstalled FunnelStage = "installed"
	StageActivated FunnelStage = "activated"
	StageToppedUp  FunnelStage = "topped_up"
)

// OrderedStages returns funnel stages in order
func OrderedStages() []FunnelStage {
	return []FunnelStage{
		StageCreated,
		StageInvited,
		StageLoggedIn,
		StageInstalled,
		StageActivated,
		StageToppedUp,
	}
}

// DisplayName returns human-readable stage name
func (s FunnelStage) DisplayName() string {
	names := map[FunnelStage]string{
		StageCreated:   "Created",
		StageInvited:   "Invited",
		StageLoggedIn:  "Logged In",
		StageInstalled: "Installed",
		StageActivated: "Activated",
		StageToppedUp:  "Topped Up",
	}
	return names[s]
}
