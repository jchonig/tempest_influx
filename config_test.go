package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tempest_influx.yml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadConfigDefaults(t *testing.T) {
	c, err := LoadConfig(t.TempDir(), "tempest_influx", nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen_Address != ":50222" || c.Influx_URL != "https://localhost:8086/api/v2/write" ||
		c.Buffer != 10240 || c.Verbose || c.Debug || c.Noop || c.Rapid_Wind {
		t.Errorf("defaults = %+v", c)
	}
}

// Environment variables override the file and flags override both.
func TestLoadConfigPrecedence(t *testing.T) {
	dir := writeConfig(t, "influx_bucket: file\ninflux_url: https://file/\ninflux_token: file\nrapid_wind: true\n")
	t.Setenv("TEMPEST_INFLUX_INFLUX_BUCKET", "env")
	t.Setenv("TEMPEST_INFLUX_INFLUX_TOKEN", "env")

	c, err := LoadConfig(dir, "tempest_influx", []string{"--influx_token", "flag", "-n"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Influx_URL != "https://file/" || c.Influx_Bucket != "env" || c.Influx_Token != "flag" ||
		!c.Rapid_Wind || !c.Noop {
		t.Errorf("config = %+v", c)
	}
}

func TestLoadConfigDebugEnablesVerbose(t *testing.T) {
	for name, tt := range map[string]struct {
		yaml string
		args []string
	}{
		"file": {"debug: true\n", nil},
		"flag": {"", []string{"-d"}},
	} {
		t.Run(name, func(t *testing.T) {
			c, err := LoadConfig(writeConfig(t, tt.yaml), "tempest_influx", tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if !c.Debug || !c.Verbose {
				t.Errorf("debug %v verbose %v", c.Debug, c.Verbose)
			}
		})
	}
}

func TestLoadConfigBadFile(t *testing.T) {
	if _, err := LoadConfig(writeConfig(t, "influx_url: [unclosed\n"), "tempest_influx", nil); err == nil {
		t.Error("no error for invalid YAML")
	}
}
