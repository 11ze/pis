package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSurfacesFromSettings(t *testing.T) {
	dir := t.TempDir()
	body := `{"packages":["npm:@nredd/pi-computer-use","npm:@amaster.ai/pi-browser-use@0.1.46","npm:pi-browser-use-lite","npm:pi-browser-use"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	computer, browser := Surfaces(dir, "", false)
	if len(computer) != 1 || computer[0].Mode != SurfaceComputerNredd {
		t.Fatalf("computer = %#v", computer)
	}
	want := []string{SurfaceBrowserAmaster, SurfaceBrowserLite, SurfaceBrowserPi}
	if len(browser) != len(want) {
		t.Fatalf("browser = %#v", browser)
	}
	for i, mode := range want {
		if browser[i].Mode != mode {
			t.Fatalf("browser[%d] = %q, want %q", i, browser[i].Mode, mode)
		}
		if browser[i].Kind != SurfaceBrowser {
			t.Fatalf("browser[%d] kind = %q", i, browser[i].Kind)
		}
	}
}

// A scoped fork and a plain entry are one surface, not two rows.
func TestSurfacesDedupeForks(t *testing.T) {
	dir := t.TempDir()
	body := `{"packages":[{"source":"npm:@amaster.ai/pi-computer-use@0.1.46"},"@amaster.ai/pi-computer-use"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	computer, _ := Surfaces(dir, "", false)
	if len(computer) != 1 || computer[0].Source != "npm:@amaster.ai/pi-computer-use@0.1.46" {
		t.Fatalf("computer = %#v", computer)
	}
}

func TestSurfacesProjectNeedsTrust(t *testing.T) {
	agent := t.TempDir()
	workspace := t.TempDir()
	project := filepath.Join(workspace, ".pi", "npm", "node_modules", "pi-browser-use-lite")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, browser := Surfaces(agent, workspace, false); len(browser) != 0 {
		t.Fatalf("untrusted project counted: %#v", browser)
	}
	if _, browser := Surfaces(agent, workspace, true); len(browser) != 1 || browser[0].Mode != SurfaceBrowserLite {
		t.Fatalf("trusted project: %#v", browser)
	}
}

// The lists feed a length check in the UI, so an empty result must be an
// empty array and never nil.
func TestSurfacesEmptyIsArrays(t *testing.T) {
	computer, browser := Surfaces(t.TempDir(), "", false)
	if computer == nil || browser == nil {
		t.Fatal("nil slice serializes to null")
	}
	if len(computer) != 0 || len(browser) != 0 {
		t.Fatalf("got %v, %v", computer, browser)
	}
}
