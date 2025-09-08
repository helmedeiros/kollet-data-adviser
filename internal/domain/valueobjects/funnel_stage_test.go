package valueobjects

import "testing"

func TestOrderedStages(t *testing.T) {
	stages := OrderedStages()

	if len(stages) != 6 {
		t.Errorf("OrderedStages() returned %d stages, want 6", len(stages))
	}

	// Test order
	expectedOrder := []FunnelStage{
		StageCreated,
		StageInvited,
		StageLoggedIn,
		StageInstalled,
		StageActivated,
		StageToppedUp,
	}

	for i, stage := range stages {
		if stage != expectedOrder[i] {
			t.Errorf("OrderedStages()[%d] = %s, want %s", i, stage, expectedOrder[i])
		}
	}
}

func TestFunnelStage_DisplayName(t *testing.T) {
	tests := []struct {
		stage FunnelStage
		want  string
	}{
		{StageCreated, "Created"},
		{StageInvited, "Invited"},
		{StageLoggedIn, "Logged In"},
		{StageInstalled, "Installed"},
		{StageActivated, "Activated"},
		{StageToppedUp, "Topped Up"},
	}

	for _, tt := range tests {
		t.Run(string(tt.stage), func(t *testing.T) {
			got := tt.stage.DisplayName()
			if got != tt.want {
				t.Errorf("DisplayName() = %s, want %s", got, tt.want)
			}
		})
	}
}
