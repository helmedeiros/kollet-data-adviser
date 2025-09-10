package cli

import (
	"fmt"

	"github.com/helio/kollet-data-extractor/internal/adapters/secondary/persistence"
	"github.com/helio/kollet-data-extractor/internal/domain/services"
	"github.com/helio/kollet-data-extractor/internal/domain/valueobjects"
	"github.com/helio/kollet-data-extractor/internal/infrastructure/database"
	"github.com/spf13/cobra"
)

// FunnelCmd returns the funnel analysis command
func FunnelCmd(dbPath string) *cobra.Command {
	return &cobra.Command{
		Use:   "funnel",
		Short: "Analyze conversion funnel",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := database.InitDB(dbPath)
			if err != nil {
				return err
			}

			repo := persistence.NewGormTravelerRepository(db)
			travelers, err := repo.FindAll(0, 0)
			if err != nil {
				return err
			}

			if len(travelers) == 0 {
				fmt.Println("No data found. Please ingest data first.")
				return nil
			}

			// Analyze funnel
			analyzer := services.NewFunnelAnalyzer()
			funnel := analyzer.AnalyzeFunnel(travelers)

			// Display results
			fmt.Println("\n=== Conversion Funnel ===")
			fmt.Printf("%-15s %10s %12s\n", "Stage", "Count", "Percentage")
			fmt.Println("-------------------------------------------")

			for _, stage := range valueobjects.OrderedStages() {
				data := funnel.StageData[stage]
				fmt.Printf("%-15s %10d %11.2f%%\n",
					stage.DisplayName(),
					data.Count,
					data.Percentage,
				)
			}

			// Display drop-offs
			fmt.Println("\n=== Drop-off Analysis ===")
			fmt.Printf("%-12s -> %-12s %12s %12s\n", "From", "To", "Drop-off", "Dropped")
			fmt.Println("-------------------------------------------------------------")

			for _, dropOff := range funnel.DropOffs {
				fmt.Printf("%-12s -> %-12s %11.2f%% %12s\n",
					dropOff.FromStage,
					dropOff.ToStage,
					dropOff.DropOffRate,
					fmt.Sprintf("%d/%d", dropOff.Dropped, dropOff.Started),
				)
			}

			return nil
		},
	}
}
