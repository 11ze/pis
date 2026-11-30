package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPlanPackagesFromSettings(t *testing.T) {
	dir := t.TempDir()
	settings := `{"packages":["npm:pi-subagents","npm:@plannotator/pi-extension@0.28.20"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	got := PlanPackages(dir, "", false)
	if len(got) != 1 || got[0].Mode != PlanModePlannotator {
		t.Fatalf("got %#v", got)
	}
	if got[0].Source != "npm:@plannotator/pi-extension@0.28.20" {
		t.Fatalf("source = %q", got[0].Source)
	}
}

func TestPlanPackagesDistinguishesPackages(t *testing.T) {
	dir := t.TempDir()
	settings := `{"packages":[{"source":"npm:@narumitw/pi-plan-mode"},{"source":"npm:@plannotator/pi-extension"}]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	got := PlanPackages(dir, "", false)
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	if got[0].Mode != PlanModePiPlan || got[1].Mode != PlanModePlannotator {
		t.Fatalf("modes = %q, %q", got[0].Mode, got[1].Mode)
	}
}

func TestPlanPackagesProjectNeedsTrust(t *testing.T) {
	agent := t.TempDir()
	workspace := t.TempDir()
	project := filepath.Join(workspace, ".pi", "npm", "node_modules", "@plannotator", "pi-extension")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := PlanPackages(agent, workspace, false); len(got) != 0 {
		t.Fatalf("untrusted project counted: %#v", got)
	}
	got := PlanPackages(agent, workspace, true)
	if len(got) != 1 || got[0].Mode != PlanModePlannotator {
		t.Fatalf("trusted project: %#v", got)
	}
}

func TestPlanPackagesIgnoresUnrelatedPackages(t *testing.T) {
	dir := t.TempDir()
	settings := `{"packages":["npm:pi-subagents","npm:cc-safety-net","npm:pi-plan-notes"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := PlanPackages(dir, "", false); len(got) != 0 {
		t.Fatalf("unrelated package matched a plan mode: %#v", got)
	}
}

func TestPlanPackagesEmptyIsArray(t *testing.T) {
	dir := t.TempDir()
	got := PlanPackages(dir, "", false)
	if got == nil {
		t.Fatal("PlanPackages returned nil; JSON would become null and the page would fail")
	}
	if len(got) != 0 {
		t.Fatalf("got %#v", got)
	}
}
