package cmd

import (
	"os"

	"github.com/arkharamadhan/go-mini-pos/config"
	"github.com/arkharamadhan/go-mini-pos/internal/logger"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var cfg *config.Config

var RootCmd = &cobra.Command{
	Use:   "go-mini-pos-service",
	Short: "go pos mini service console",
	Long:  `This is go pos mini service console`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		loadedCfg, err := config.Load()
		if err != nil {
			return err
		}

		cfg = loadedCfg
		logger.SetupLogger(cfg.Log, cfg.App.Env)
		return nil
	},
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		log.Error(err)
		os.Exit(1)
	}
}
