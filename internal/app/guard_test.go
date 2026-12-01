package app

import (
	"testing"

	"pis/internal/guard"
	"pis/internal/settings"
)

func TestEffectiveGuardPolicy(t *testing.T) {
	base := settings.Defaults()
	if got := EffectiveGuardPolicy(base, nil); got != "smart" {
		t.Fatalf("smart default: %q", got)
	}
	disabled := base
	disabled.Permissions.Disabled = true
	if got := EffectiveGuardPolicy(disabled, nil); got != "off" {
		t.Fatalf("disabled: %q", got)
	}
	allow := base
	allow.Permissions.Policy = settings.PolicyAllow
	if got := EffectiveGuardPolicy(allow, nil); got != "off" {
		t.Fatalf("allow: %q", got)
	}
	if got := EffectiveGuardPolicy(base, []guard.GuardPackage{{Name: "cc-safety-net", Kind: guard.KindApproval}}); got != "off" {
		t.Fatalf("detected guard should disable ours: %q", got)
	}
	forced := base
	// A sandbox contains commands but decides no approvals, so it does not
	// replace PiS's prompts.
	sandbox := []guard.GuardPackage{{Name: "pi-sandbox", Kind: guard.KindSandbox}}
	if got := EffectiveGuardPolicy(base, sandbox); got != "smart" {
		t.Fatalf("sandbox should keep ours on: %q", got)
	}
	forced.Permissions.Force = true
	if got := EffectiveGuardPolicy(forced, []guard.GuardPackage{{Name: "cc-safety-net", Kind: guard.KindApproval}}); got != "smart" {
		t.Fatalf("forced: %q", got)
	}
}
