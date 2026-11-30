package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// PlanMode names one way to plan. PiS has a built-in plan mode; an installed
// package can replace it. Only one runs at a time.
const (
	PlanModePis         = "pis"
	PlanModePlannotator = "plannotator"
	PlanModePiPlan      = "pi-plan-mode"
)

// PlanPackage is a detected planning extension. Source is the pi package
// source string, so the settings dialog can name it exactly.
type PlanPackage struct {
	Mode   string `json:"mode"`
	Source string `json:"source"`
}

// planSlug maps a package source to the mode it provides. Matching is on the
// package name, so a pinned version and a plain entry both resolve.
func planSlug(source string) string {
	low := strings.ToLower(strings.TrimSpace(source))
	if low == "" {
		return ""
	}
	// npm:name@1.2.3 and git URLs both end in the package name.
	if strings.Contains(low, "pi-plan-mode") {
		return PlanModePiPlan
	}
	if strings.Contains(low, "plannotator") {
		return PlanModePlannotator
	}
	return ""
}

// PlanPackages returns the installed planning extensions. User packages come
// first; a project-local package counts only when the project is trusted.
// Detection is advisory: PiS never disables or edits a user package.
func PlanPackages(agentDir, workspace string, trusted bool) []PlanPackage {
	out := []PlanPackage{}
	seen := map[string]bool{}
	add := func(source string) {
		mode := planSlug(source)
		if mode == "" || seen[mode] {
			return
		}
		seen[mode] = true
		out = append(out, PlanPackage{Mode: mode, Source: source})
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
		// pi installs project packages under <workspace>/.pi/npm/node_modules.
		roots = append(roots, filepath.Join(workspace, ".pi", "npm", "node_modules"))
	}
	for _, root := range roots {
		for _, rel := range []string{
			"pi-plan-mode",
			"@narumitw/pi-plan-mode",
			"@plannotator/pi-extension",
		} {
			if _, err := os.Stat(filepath.Join(root, rel, "package.json")); err == nil {
				add(rel)
			}
		}
	}
	return out
}
