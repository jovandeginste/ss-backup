package main

import (
	"os"

	"github.com/jovandeginste/ss-backup/pkg/smartschool"
	"github.com/spf13/cobra"
)

func main() {
	var configFile string

	rootCmd := &cobra.Command{
		Use:          "ss-backup [config]",
		Short:        "Back up Smartschool albums, results and messages",
		SilenceUsage: true,
		Args:         cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				configFile = args[0]
			}

			config, err := smartschool.LoadConfig(configFile)
			if err != nil {
				return err
			}

			ss, err := smartschool.NewSmartSchoolClient(*config)
			if err != nil {
				return err
			}

			return ss.Run()
		},
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "ss-backup", "config file")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
