package chaos

import (
	"testing"
	"time"
)

func TestParseCommand(t *testing.T) {
	valid := []struct {
		in     string
		action string
		target string
	}{
		{"chaos:kill:node-03", "kill", "node-03"},
		{"  CHAOS:HEAL:NODE-01  ", "heal", "node-01"},
		{"chaos:reset", "reset", ""},
	}
	for _, tc := range valid {
		cmd, err := ParseCommand(tc.in)
		if err != nil {
			t.Fatalf("expected valid command for %q, got err: %v", tc.in, err)
		}
		if cmd.Action != tc.action || cmd.Target != tc.target {
			t.Fatalf("for %q got %+v, want action=%s target=%s", tc.in, cmd, tc.action, tc.target)
		}
	}

	invalid := []string{
		"hello world",
		"chaos:kill:node-06",
		"chaos:kill:node-01; rm -rf /",
		"chaos:drop:node-01",
		"chaos:reset:node-01",
		"chaos:heal:",
	}
	for _, in := range invalid {
		if _, err := ParseCommand(in); err == nil {
			t.Fatalf("expected error for invalid command %q", in)
		}
	}
}

func TestRaftQuorumLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	c := DefaultCluster(now)

	// Kill leader node-01 -> triggers election to node-02, term becomes 2, still has quorum (4/5)
	msg := c.Apply(Command{Action: "kill", Target: "node-01"}, "alice", now)
	if c.Term != 2 || c.Leader != "node-02" || !c.HasQuorum() || c.StatusLabel() != "DEGRADED" {
		t.Fatalf("unexpected state after leader kill: %+v (%s)", c, msg)
	}
	if c.FaultsSurvived != 1 {
		t.Fatalf("expected FaultsSurvived=1, got %d", c.FaultsSurvived)
	}

	// Kill follower node-03 -> still 3/5 DEGRADED, leader unchanged
	c.Apply(Command{Action: "kill", Target: "node-03"}, "bob", now)
	if c.Term != 2 || c.Leader != "node-02" || c.AliveCount() != 3 || !c.HasQuorum() {
		t.Fatalf("unexpected state after 2nd kill: %+v", c)
	}

	// Kill node-04 -> 2/5 NO QUORUM, leader cleared
	c.Apply(Command{Action: "kill", Target: "node-04"}, "eve$(whoami)", now)
	if c.HasQuorum() || c.Leader != "" || c.StatusLabel() != "NO QUORUM" {
		t.Fatalf("expected NO QUORUM after 3rd kill, got %+v", c)
	}
	if c.LastActor != "evewhoami" {
		t.Fatalf("expected sanitized actor evewhoami, got %q", c.LastActor)
	}

	// Heal node-03 -> 3/5 quorum restored, new election increments term to 3
	c.Apply(Command{Action: "heal", Target: "node-03"}, "carol", now)
	if !c.HasQuorum() || c.Leader != "node-02" || c.Term != 3 {
		t.Fatalf("expected quorum restored and leader elected at term 3, got %+v", c)
	}

	// Reset -> all 5/5 HEALTHY
	c.Apply(Command{Action: "reset"}, "dave", now)
	if c.AliveCount() != 5 || c.StatusLabel() != "HEALTHY" || c.Leader != "node-01" {
		t.Fatalf("expected full healthy reset, got %+v", c)
	}
}
