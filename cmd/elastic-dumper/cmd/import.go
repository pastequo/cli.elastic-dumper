package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/repo/disk"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/repo/elastic"
	"github.com/pastequo/cli.elastic-dumper/internal/log"
	"github.com/pastequo/cli.elastic-dumper/internal/processing"
	"github.com/pastequo/cli.elastic-dumper/internal/version"
)

// importCmd represents the import command
var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import json like data into elastic",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// Parse config
		c, err := config.Parse(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to parse config %s: %w", cfgFile, err)
		}

		conf = c

		// Init logger
		err = log.Init(conf.Logs)
		if err != nil {
			return fmt.Errorf("failed to init logger: %w", err)
		}

		// Dump generic info
		logger := log.Logger("init")

		logger.V(1).Info("Start importing",
			"version", version.Version,
			"revision", version.Revision,
			"branch", version.Branch,
			"build_user", version.BuildUser,
			"build_date", version.BuildDate,
		)
		logger.V(1).Info("Using config", "config", fmt.Sprintf("%+v", conf))

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.Logger("main")
		ctx := context.Background()

		reader, err := disk.NewDocumentReader(file, conf.File)
		if err != nil {
			logger.Error(err, "failed to create reader")

			return err
		}

		writer, err := elastic.NewDocumentWriter(index, conf.Elastic)
		if err != nil {
			logger.Error(err, "failed to create reader")

			return err
		}

		dumper := processing.NewDumper(reader, writer)

		err = dumper.Dump(ctx)
		if err != nil {
			logger.Error(err, "failed to dump index")

			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(importCmd)

	importCmd.Flags().StringVarP(&index, "index", "i", "", "index to write")
	importCmd.Flags().StringVarP(&file, "input-file", "f", "", "file to read")
}
