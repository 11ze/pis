package agent

import (
	"strings"
	"testing"
)

func TestReadRecordsSkipsOversizedLine(t *testing.T) {
	var lines []string
	var long int
	readRecords(strings.NewReader("ok\n123456789\nafter\n"), 8,
		func(line []byte) { lines = append(lines, string(line)) },
		func() { long++ },
	)
	if strings.Join(lines, "|") != "ok|after" {
		t.Fatalf("lines = %v", lines)
	}
	if long != 1 {
		t.Fatalf("tooLong = %d, want 1", long)
	}
}

func TestReadRecordsKeepsFinalLineWithoutNewline(t *testing.T) {
	var lines []string
	readRecords(strings.NewReader("one\ntail"), 16,
		func(line []byte) { lines = append(lines, string(line)) },
		nil,
	)
	if strings.Join(lines, "|") != "one|tail" {
		t.Fatalf("lines = %v", lines)
	}
}

// A Scanner stops at the first token over its limit and leaves the pipe
// unread, which blocks the child on write and freezes the crash tail.
func TestReadStderrKeepsDrainingAfterAnOversizedLine(t *testing.T) {
	p := &process{}
	huge := strings.Repeat("x", 2<<20) + "\n"
	p.readStderr(strings.NewReader(huge + "after-huge\n"))
	if got := p.StderrTail(); got != "after-huge" {
		t.Fatalf("tail = %q", got)
	}
}
