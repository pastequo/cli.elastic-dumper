package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/log"
	"github.com/pastequo/cli.elastic-dumper/internal/version"
)

type DiskUsage struct {
	Index struct {
		Fields map[string]Field
	} `json:"assisted-installer-events-test"`
}

type Field struct {
	TotalInBytes int `json:"total_in_bytes"`
}

// usageCmd represents the usage command
var usageCmd = &cobra.Command{
	Use:   "usage",
	Short: "Analysis of disk usage result from elastic",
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

		diskUsage, err := readInput()
		if err != nil {
			logger.Error(err, "failed to read input", "file", file)

			return err
		}

		usages := make(map[string]int)

		for field, usage := range diskUsage.Index.Fields {
			names := generateNames(field)

			for _, name := range names {
				usages[name] += usage.TotalInBytes
			}
		}

		err = dumpOutput(usages)
		if err != nil {
			logger.Error(err, "failed to dump output")

			return err
		}

		return nil
	},
}

func readInput() (DiskUsage, error) {
	ret := DiskUsage{}

	file, err := os.Open(file)
	if err != nil {
		return ret, fmt.Errorf("failed to open file: %w", err)
	}

	b, err := io.ReadAll(file)
	if err != nil {
		return ret, fmt.Errorf("failed to read file: %w", err)
	}

	err = json.Unmarshal(b, &ret)
	if err != nil {
		return ret, fmt.Errorf("failed to marshal data: %w", err)
	}

	return ret, nil
}

func generateNames(field string) []string {
	names := strings.Split(field, ".")

	prefix := ""
	ret := make([]string, 0, len(names))

	for _, name := range names {
		if prefix == "" {
			prefix = name
		} else {
			prefix = fmt.Sprintf("%s.%s", prefix, name)
		}

		ret = append(ret, prefix)
	}

	return ret
}

func dumpOutput(usages map[string]int) error {
	keys := make(sort.StringSlice, 0, len(usages))
	for field := range usages {
		keys = append(keys, field)
	}

	keys.Sort()

	f, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("failed to create output %s: %w", output, err)
	}

	defer f.Close()

	for _, key := range keys {
		tab := computeTab(key)
		bytes := humanize.Bytes(uint64(usages[key]))

		line := fmt.Sprintf("%s%s: %s\n", tab, key, bytes)

		_, err = f.Write([]byte(line))
		if err != nil {
			return fmt.Errorf("failed to write line %s: %w", line, err)
		}
	}

	return nil
}

func computeTab(key string) string {
	ret := ""
	nbTab := strings.Count(key, ".")

	for range nbTab {
		ret = fmt.Sprintf("  %s", ret)
	}

	return ret
}

func init() {
	rootCmd.AddCommand(usageCmd)

	usageCmd.Flags().StringVarP(&file, "input-file", "i", "", "file to read")
	usageCmd.Flags().StringVarP(&output, "output-file", "o", "", "file to write")
}
