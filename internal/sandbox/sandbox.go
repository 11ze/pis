// Package sandbox confines a pi process to the project folder while the
// sandbox setting is on. It is a write boundary, not an approval system:
// reads, credentials, and the network stay open.
package sandbox

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// profile is a macOS seatbelt policy. It allows everything, denies every
// write, then re-allows the places pi must write: the project, its own
// configuration and session folders, the plan file, and temporary storage.
// Reads stay open, so pi still reads credentials and models from ~/.pi.
const profile = `(version 1)
(allow default)
(deny file-write*)
(allow file-write*
%s)
`

// Writes are the places a sandboxed pi may write.
type Writes struct {
	Project     string
	AgentDir    string
	SessionDirs []string
	PlanFile    string
}

// Supported reports whether this platform has a sandbox to use.
func Supported() bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	_, err := exec.LookPath("sandbox-exec")
	return err == nil
}

// Sweep removes profiles a previous run left behind. A quit or a crash skips
// the exit cleanup, and each profile is one small file per session.
func Sweep() {
	dirs, err := filepath.Glob(filepath.Join(os.TempDir(), "pis-sandbox-*"))
	if err != nil {
		return
	}
	for _, dir := range dirs {
		os.RemoveAll(dir)
	}
}

// Wrap returns the executable, arguments, and a cleanup to run when the
// process exits. It fails rather than starting an unconfined process, so the
// caller can report the problem.
func Wrap(exe string, args []string, w Writes) (string, []string, func(), error) {
	noop := func() {}
	if !Supported() {
		return "", nil, noop, fmt.Errorf("the PiS sandbox needs macOS with sandbox-exec")
	}
	for _, p := range writablePaths(w) {
		// The policy is an s-expression: a quote or backslash in a path
		// could end the string early and change the rule.
		if strings.ContainsAny(p, "\"\\") {
			return "", nil, noop, fmt.Errorf("sandbox: path cannot be quoted in the policy: %s", p)
		}
	}
	dir, err := os.MkdirTemp("", "pis-sandbox-")
	if err != nil {
		return "", nil, noop, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	path := filepath.Join(dir, "profile.sb")
	if err := os.WriteFile(path, []byte(renderProfile(w)), 0o600); err != nil {
		cleanup()
		return "", nil, noop, err
	}
	return "sandbox-exec", append([]string{"-f", path, exe}, args...), cleanup, nil
}

// writablePaths lists every directory the policy allows a write in.
func writablePaths(w Writes) []string {
	paths := []string{w.Project, w.AgentDir, os.TempDir(), "/dev"}
	if w.PlanFile != "" {
		paths = append(paths, filepath.Dir(w.PlanFile))
	}
	paths = append(paths, w.SessionDirs...)
	if home, err := os.UserHomeDir(); err == nil {
		// Go, bun, and macOS caches are read-and-write for build tooling.
		paths = append(paths,
			filepath.Join(home, "Library", "Caches"),
			filepath.Join(home, ".bun"),
			filepath.Join(home, "go"),
		)
	}
	return paths
}

// renderProfile fills the policy with the writable paths.
func renderProfile(w Writes) string {
	return fmt.Sprintf(profile, profileFor(w))
}

// profileFor renders the allow list. Paths are resolved, because the policy
// matches real paths and /tmp is a symlink to /private/tmp.
func profileFor(w Writes) string {
	paths := writablePaths(w)
	seen := map[string]bool{}
	rules := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == "" {
			continue
		}
		real := p
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			real = resolved
		}
		if seen[real] {
			continue
		}
		seen[real] = true
		rules = append(rules, fmt.Sprintf("  (subpath %q)", real))
	}
	return strings.Join(rules, "\n")
}
