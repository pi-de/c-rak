package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"nex/internal/app"
	"nex/internal/config"
	"nex/internal/database"
	"nex/internal/server"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start nex",

	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}

		db, err := database.Connect(cfg)
		if err != nil {
			return err
		}

		if err := database.Migrate(db); err != nil {
			return err
		}
		
		application := app.New(db)
		fmt.Println("Database connected and migrated successfully.")
		return server.Start(application)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
