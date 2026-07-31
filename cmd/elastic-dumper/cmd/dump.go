package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/repo/disk"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/repo/kibana"
	"github.com/pastequo/cli.elastic-dumper/internal/log"
	"github.com/pastequo/cli.elastic-dumper/internal/processing"
	"github.com/pastequo/cli.elastic-dumper/internal/version"
)

// dumpCmd represents the dump command
var dumpCmd = &cobra.Command{
	Use:   "dump",
	Short: "Dump elastic index behind a proxy into a file",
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

		logger.V(1).Info("Start dumping",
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

		reader := kibana.NewDocumentReader(index, conf.Kibana)

		writer, err := disk.NewDocumentWriter(file)
		if err != nil {
			logger.Error(err, "failed to create writer")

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
	rootCmd.AddCommand(dumpCmd)

	dumpCmd.Flags().StringVarP(&index, "index", "i", "", "index to read")
	dumpCmd.Flags().StringVarP(&file, "output-file", "o", "", "file to write")
}
