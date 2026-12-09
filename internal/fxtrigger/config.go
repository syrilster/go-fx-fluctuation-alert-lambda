package fxtrigger

import (
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ToEmail          string  //from Env
	FromEmail        string  `yaml:"fromEmail"`
	AWSRegion        string  `yaml:"awsRegion"`
	ExchangeEndpoint string  `yaml:"exchangeEndpoint"`
	ThresholdPercent float64 `yaml:"thresholdPercent"`
	FXTableName      string  `yaml:"fxTableName"`
	LowerBound       float64 //From env
	UpperBound       float64 //From env
	AppID            string  //From env
}

// configDir is the only directory config files may be read from (relative to the
// Lambda working directory). It is a var so tests can point it elsewhere.
var configDir = "config"

// getConfig loads the YAML config named by path. Only the file name is used and it
// is resolved inside configDir via os.Root, so the path cannot escape that directory.
func (c *Config) getConfig(path string) *Config {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	root, err := os.OpenRoot(configDir)
	if err != nil {
		log.Error("Invalid Config Directory", slog.Any("error", err))
		return nil
	}
	defer func() {
		if cerr := root.Close(); cerr != nil {
			log.Error("Unable to close config directory", slog.Any("error", cerr))
		}
	}()

	bytes, err := root.ReadFile(filepath.Base(path))
	if err != nil {
		log.Error("Invalid Config Path", slog.Any("error", err))
		return nil
	}

	err = yaml.Unmarshal(bytes, c)
	if err != nil {
		log.Error("Unable to marshall successfully", slog.Any("error", err))
		return nil
	}
	return c
}
