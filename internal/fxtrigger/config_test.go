package fxtrigger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validConfigYAML = `
fromEmail: alerts@example.com
awsRegion: ap-south-1
exchangeEndpoint: https://openexchangerates.org/api
thresholdPercent: 2.5
fxTableName: fx-rates
`

// useConfigDir points configDir at dir for the duration of the test.
func useConfigDir(t *testing.T, dir string) {
	t.Helper()
	orig := configDir
	configDir = dir
	t.Cleanup(func() { configDir = orig })
}

func writeConfigFile(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}

func TestGetConfig(t *testing.T) {
	dir := t.TempDir()
	useConfigDir(t, dir)
	writeConfigFile(t, dir, "prod.yaml", validConfigYAML)
	writeConfigFile(t, dir, "bad.yaml", "fromEmail: [unclosed")

	tests := []struct {
		name    string
		path    string
		wantNil bool
	}{
		{name: "file name only", path: "prod.yaml"},
		{name: "relative path with directory", path: "config/prod.yaml"},
		{name: "absolute path", path: "/var/task/config/prod.yaml"},
		{name: "missing file", path: "missing.yaml", wantNil: true},
		{name: "invalid yaml", path: "bad.yaml", wantNil: true},
		{name: "empty path", path: "", wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Config
			got := c.getConfig(tt.path)
			if tt.wantNil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Same(t, &c, got)
			assert.Equal(t, Config{
				FromEmail:        "alerts@example.com",
				AWSRegion:        "ap-south-1",
				ExchangeEndpoint: "https://openexchangerates.org/api",
				ThresholdPercent: 2.5,
				FXTableName:      "fx-rates",
			}, *got)
		})
	}
}

func TestGetConfigRestrictedToConfigDir(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "config")
	require.NoError(t, os.Mkdir(dir, 0o700))
	useConfigDir(t, dir)
	// secret.yaml lives outside configDir and must never be read.
	writeConfigFile(t, parent, "secret.yaml", validConfigYAML)

	var c Config
	assert.Nil(t, c.getConfig("../secret.yaml"))
	assert.Nil(t, c.getConfig(filepath.Join(parent, "secret.yaml")))
}

func TestGetConfigRejectsSymlinkEscape(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "config")
	require.NoError(t, os.Mkdir(dir, 0o700))
	useConfigDir(t, dir)
	writeConfigFile(t, parent, "secret.yaml", validConfigYAML)
	require.NoError(t, os.Symlink(filepath.Join(parent, "secret.yaml"), filepath.Join(dir, "link.yaml")))

	var c Config
	assert.Nil(t, c.getConfig("link.yaml"))
}

func TestGetConfigMissingConfigDir(t *testing.T) {
	useConfigDir(t, filepath.Join(t.TempDir(), "does-not-exist"))

	var c Config
	assert.Nil(t, c.getConfig("prod.yaml"))
}
