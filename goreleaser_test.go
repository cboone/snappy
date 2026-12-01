package main

import (
	"slices"
	"testing"

	"github.com/spf13/viper"

	"github.com/cboone/snappy/internal/service"
)

func TestCaskLaunchAgentCleanup(t *testing.T) {
	config := viper.New()
	config.SetConfigFile(".goreleaser.yml")
	if err := config.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	var casks []struct {
		Name      string
		Binaries  []string
		Uninstall map[string]any
		Zap       struct{ Launchctl []string }
	}
	if err := config.UnmarshalKey("homebrew_casks", &casks); err != nil {
		t.Fatal(err)
	}
	for _, cask := range casks {
		if cask.Name != "snappy-tm" {
			continue
		}
		if !slices.Contains(cask.Binaries, "snappy") {
			t.Error("snappy-tm must install the stable snappy link")
		}
		if _, ok := cask.Uninstall["launchctl"]; ok {
			t.Error("snappy-tm uninstall launchctl can remove the LaunchAgent during upgrades")
		}
		if !slices.Contains(cask.Zap.Launchctl, service.DefaultLabel) {
			t.Errorf("snappy-tm zap launchctl must clean up %s", service.DefaultLabel)
		}
		return
	}
	t.Fatal("snappy-tm cask missing from .goreleaser.yml")
}
