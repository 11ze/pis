package guard

import "strings"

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
	for _, source := range configuredSources(agentDir, workspace, trusted) {
		add(source)
	}
	for _, source := range installedSources(agentDir, workspace, trusted, []string{"pi-goal-x", "pi-codex-goal"}) {
		add(source)
	}
	return out
}
