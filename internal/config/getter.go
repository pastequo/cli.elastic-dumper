package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const prefix = "ELASTICDUMPER"

// Below all the different keys used to configure this service.
const (
	logsLevel   = "logs.level"
	logsEncoder = "logs.encoder"
)

var conf Config

// Parse reads the configuration file given as parameter.
func Parse(confFile string) (Config, error) {
	setDefault()

	viper.SetEnvPrefix(prefix)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv() // read in environment variables that match

	if len(confFile) > 0 {
		viper.SetConfigFile(confFile)

		err := viper.ReadInConfig()
		if err != nil {
			return conf, fmt.Errorf("failed to read config file %v: %w", confFile, err)
		}
	}

	err := viper.Unmarshal(&conf)
	if err != nil {
		return conf, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return conf, nil
}

// Get returns all configuration.
// Passwords and sensitive information should be hidden with by implementing Stringer.
func Get() Config {
	return conf
}

// GetLoggerConfig returns the configuration to set to the logger.
func GetLoggerConfig() Logger {
	return conf.Logs
}

// GetKibanaConfig returns the configuration to talk to kibana.
func GetKibanaConfig() Kibana {
	return conf.Kibana
}

// GetFileConfig returns the configuration to read a data file.
func GetFileConfig() File {
	return conf.File
}

// GetElasticConfig returns the configuration to talk to elastic.
func GetElasticConfig() Elastic {
	return conf.Elastic
}

// nolint: gomnd
func setDefault() {
	viper.SetDefault(logsLevel, 12)
	viper.SetDefault(logsEncoder, EncoderTypeConsole)
}
