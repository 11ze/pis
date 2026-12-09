package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// GoalMode names one goal implementation. PiS has a built-in standing goal;
// an installed package can replace the Goal button. One runs at a time, and
// "off" hides the Goal button.
const (
	GoalModePis   = "pis"
	GoalModeGoalX = "pi-goal-x"
	GoalModeCodex = "pi-codex-goal"
	GoalModeOff   = "off"
)

// GoalPackage is a detected goal extension. Source is the pi package source
// string, so the settings dialog can name it exactly.
type GoalPackage struct {
	Mode   string `json:"mode"`
	Source string `json:"source"`
}

// goalSlug maps a package source to the mode it provides. Matching is on the
// package name, so a pinned version and a plain entry both resolve.
func goalSlug(source string) string {
	low := strings.ToLower(strings.TrimSpace(source))
	if low == "" {
		return ""
	}
	if strings.Contains(low, "pi-codex-goal") {
		return GoalModeCodex
	}
	if strings.Contains(low, "pi-goal-x") {
		return GoalModeGoalX
	}
	return ""
}

// GoalPackages returns the installed goal extensions. User packages come
// first; a project-local package counts only when the project is trusted.
// Detection is advisory: PiS never disables or edits a user package.
func GoalPackages(agentDir, workspace string, trusted bool) []GoalPackage {
	out := []GoalPackage{}
	seen := map[string]bool{}
	add := func(source string) {
		mode := goalSlug(source)
		if mode == "" || seen[mode] {
			return
		}
		seen[mode] = true
		out = append(out, GoalPackage{Mode: mode, Source: source})
	}

	settings := []string{filepath.Join(agentDir, "settings.json")}
	if workspace != "" && trusted {
		settings = append(settings, filepath.Join(workspace, ".pi", "settings.json"))
	}
	for _, path := range settings {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var cfg struct {
			Packages []any `json:"packages"`
		}
		if json.Unmarshal(data, &cfg) != nil {
			continue
		}
		for _, raw := range cfg.Packages {
			switch v := raw.(type) {
			case string:
				add(v)
			case map[string]any:
				if s, ok := v["source"].(string); ok {
					add(s)
				}
			}
		}
	}

	roots := []string{filepath.Join(agentDir, "npm", "node_modules")}
	if workspace != "" && trusted {
		roots = append(roots, filepath.Join(workspace, ".pi", "npm", "node_modules"))
	}
	for _, root := range roots {
		for _, rel := range []string{"pi-goal-x", "pi-codex-goal"} {
			if _, err := os.Stat(filepath.Join(root, rel, "package.json")); err == nil {
				add(rel)
			}
		}
	}
	return out
}
