package mcp

import (
	"testing"

	"github.com/svtech-code/sv-memory/internal/config"
)

func TestNewDormantServerExposesZeroTools(t *testing.T) {
	srv := NewDormantServer()
	if got := len(srv.ListTools()); got != 0 {
		t.Fatalf("expected 0 tools in dormant server, got %d", got)
	}
}

func TestNewServerDormantWhenInactive(t *testing.T) {
	settings := config.DefaultSettings()
	settings.RequireInit = true

	// nil pool proves NewServer does not touch the database when inactive.
	inactiveCfg := &config.Config{
		ProjectID:   "uninit-proj",
		ProjPath:    t.TempDir(),
		Initialized: false,
		Settings:    settings,
	}
	if got := len(NewServer(nil, inactiveCfg).ListTools()); got != 0 {
		t.Fatalf("expected 0 tools for inactive config, got %d", got)
	}
	if got := len(NewServer(nil, nil).ListTools()); got != 0 {
		t.Fatalf("expected 0 tools for nil config, got %d", got)
	}

	// Disabling require_init activates the server even without Initialized=true.
	legacySettings := settings
	legacySettings.RequireInit = false
	legacyCfg := &config.Config{
		ProjectID:   "legacy-proj",
		ProjPath:    t.TempDir(),
		Initialized: false,
		Settings:    legacySettings,
	}
	if got := len(NewServer(nil, legacyCfg).ListTools()); got == 0 {
		t.Fatal("expected tools to be registered when require_init=false")
	}
}
