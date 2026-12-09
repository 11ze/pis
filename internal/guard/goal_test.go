package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoalPackagesFromSettings(t *testing.T) {
	dir := t.TempDir()
	settings := `{"packages":["npm:pi-subagents","npm:pi-goal-x@0.36.1","npm:pi-codex-goal"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	got := GoalPackages(dir, "", false)
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	if got[0].Mode != GoalModeGoalX || got[1].Mode != GoalModeCodex {
		t.Fatalf("modes = %q, %q", got[0].Mode, got[1].Mode)
	}
}

func TestGoalPackagesFromNodeModules(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "npm", "node_modules", "pi-goal-x")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := GoalPackages(dir, "", false)
	if len(got) != 1 || got[0].Mode != GoalModeGoalX {
		t.Fatalf("got %#v", got)
	}
}

func TestGoalPackagesProjectNeedsTrust(t *testing.T) {
	agent := t.TempDir()
	workspace := t.TempDir()
	project := filepath.Join(workspace, ".pi", "npm", "node_modules", "pi-codex-goal")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := GoalPackages(agent, workspace, false); len(got) != 0 {
		t.Fatalf("untrusted project counted: %#v", got)
	}
	got := GoalPackages(agent, workspace, true)
	if len(got) != 1 || got[0].Mode != GoalModeCodex {
		t.Fatalf("trusted project: %#v", got)
	}
}

func TestGoalPackagesIgnoresUnrelatedPackages(t *testing.T) {
	dir := t.TempDir()
	settings := `{"packages":["npm:pi-subagents","npm:cc-safety-net","npm:pi-goal-notes"]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := GoalPackages(dir, "", false); len(got) != 0 {
		t.Fatalf("unrelated package matched a goal mode: %#v", got)
	}
}

func TestGoalPackagesEmptyIsArray(t *testing.T) {
	dir := t.TempDir()
	got := GoalPackages(dir, "", false)
	if got == nil {
		t.Fatal("GoalPackages returned nil; JSON would become null and the page would fail")
	}
	if len(got) != 0 {
		t.Fatalf("got %#v", got)
	}
}
