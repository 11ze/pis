package agent

import "testing"

func TestCloseAndShutdownBeforeProcessStarts(t *testing.T) {
	m := NewManager(func(Event) {})

	m.sessions["starting"] = &session{}
	m.Close("starting")

	m.sessions["shutting-down"] = &session{}
	m.Shutdown()
}
