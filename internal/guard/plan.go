package guard

import "strings"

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
	for _, source := range configuredSources(agentDir, workspace, trusted) {
		add(source)
	}
	rels := []string{"pi-plan-mode", "@narumitw/pi-plan-mode", "@plannotator/pi-extension"}
	for _, source := range installedSources(agentDir, workspace, trusted, rels) {
		add(source)
	}
	return out
}
