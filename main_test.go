package main

import (
	"slices"
	"testing"

	"lyn.tools/launcher/lyn"
)

func TestStartHiddenArg(t *testing.T) {
	if !startHiddenArg([]string{"--debug", "--start-hidden"}) {
		t.Fatal("expected start hidden argument")
	}
	if startHiddenArg([]string{"--debug", "--start-hidden=false"}) {
		t.Fatal("did not expect start hidden argument")
	}
}

func TestWailsOptionsDisableResize(t *testing.T) {
	options := newWailsOptions(lyn.NewApp())
	if !options.DisableResize {
		t.Fatal("expected launcher window resize to be disabled")
	}
	if options.Width != 640 || options.Height != 306 {
		t.Fatalf("unexpected launcher size %dx%d", options.Width, options.Height)
	}
}

func TestWindowModeFromArgs(t *testing.T) {
	if windowModeFromArgs([]string{"--debug", "--settings-window"}) != lyn.SettingsWindowMode {
		t.Fatal("expected settings mode")
	}
	if windowModeFromArgs([]string{"--debug"}) != lyn.LauncherWindowMode {
		t.Fatal("expected launcher mode")
	}
}

type recordingWindow struct{ calls []string }

func (w *recordingWindow) Show()   { w.calls = append(w.calls, "show") }
func (w *recordingWindow) Toggle() { w.calls = append(w.calls, "toggle") }

func TestSecondInstanceTogglesOnlyWhenAsked(t *testing.T) {
	window := &recordingWindow{}
	handleSecondInstance(window, nil)
	handleSecondInstance(window, []string{"--start-hidden"})
	handleSecondInstance(window, []string{"--toggle"})
	if !slices.Equal(window.calls, []string{"show", "show", "toggle"}) {
		t.Fatalf("unexpected window calls %v", window.calls)
	}
}

func TestShowOnStartupOverridesHiddenStartup(t *testing.T) {
	app := lyn.NewApp()
	config := lyn.DefaultConfig()
	config.Startup.Enabled = true
	config.Startup.StartHidden = true
	app.UseConfig(config)
	if !app.StartHidden() {
		t.Fatal("expected configured startup to be hidden")
	}
	app.ShowOnStartup()
	if app.StartHidden() {
		t.Fatal("expected --toggle startup to show the launcher")
	}
}

func TestSingleInstanceLockLauncherOnly(t *testing.T) {
	launcher := newWailsOptions(lyn.NewApp())
	if launcher.SingleInstanceLock == nil {
		t.Fatal("expected launcher to hold a single-instance lock")
	}
	if launcher.SingleInstanceLock.UniqueId != singleInstanceID {
		t.Fatalf("unexpected lock id %q", launcher.SingleInstanceLock.UniqueId)
	}
	settings := lyn.NewApp()
	settings.SetWindowMode(lyn.SettingsWindowMode)
	if newWailsOptions(settings).SingleInstanceLock != nil {
		t.Fatal("expected settings window to skip the single-instance lock")
	}
}

func TestWailsOptionsSettingsWindow(t *testing.T) {
	app := lyn.NewApp()
	app.SetWindowMode(lyn.SettingsWindowMode)
	options := newWailsOptions(app)
	if options.Title != "Lyn Settings" {
		t.Fatalf("unexpected title %q", options.Title)
	}
	if options.DisableResize {
		t.Fatal("expected settings window resize to be enabled")
	}
	if options.AlwaysOnTop {
		t.Fatal("expected settings window to not be always on top")
	}
	if options.Width != 720 || options.Height != 650 {
		t.Fatalf("unexpected settings size %dx%d", options.Width, options.Height)
	}
}
