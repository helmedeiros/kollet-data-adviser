package cli

import (
	"fmt"

	"github.com/helio/kollet-data-extractor/internal/adapters/secondary/persistence"
	"github.com/helio/kollet-data-extractor/internal/infrastructure/database"
	"github.com/spf13/cobra"
)

// BehaviorCmd returns the user behavior analysis command
func BehaviorCmd(dbPath string) *cobra.Command {
	return &cobra.Command{
		Use:   "behavior",
		Short: "Analyze user behavior (repeat vs one-time users)",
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

			// Calculate behavior stats
			totalUsers := len(travelers)
			repeatUsers := 0
			for _, t := range travelers {
				if t.IsRepeatUser() {
					repeatUsers++
				}
			}
			oneTimeUsers := totalUsers - repeatUsers
			repeatPercentage := (float64(repeatUsers) / float64(totalUsers)) * 100

			// Display results
			fmt.Println("\n=== User Behavior Analysis ===")
			fmt.Printf("%-20s %10s\n", "Metric", "Value")
			fmt.Println("----------------------------------")
			fmt.Printf("%-20s %10d\n", "Total Users", totalUsers)
			fmt.Printf("%-20s %10d\n", "Repeat Users", repeatUsers)
			fmt.Printf("%-20s %10d\n", "One-time Users", oneTimeUsers)
			fmt.Printf("%-20s %9.2f%%\n", "Repeat User %", repeatPercentage)

			return nil
		},
	}
}
