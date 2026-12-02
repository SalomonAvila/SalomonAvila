package chaos

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// Node represents a node in the 5-node Raft consensus cluster.
type Node struct {
	ID    string `json:"id"`
	Zone  string `json:"zone"`
	Alive bool   `json:"alive"`
}

// Cluster holds the persisted state of the interactive Chaos Monkey cluster.
type Cluster struct {
	Term           int       `json:"term"`
	Leader         string    `json:"leader"`
	QuorumSize     int       `json:"quorum_size"`
	EventsCount    int       `json:"events_count"`
	FaultsSurvived int       `json:"faults_survived"`
	LastAction     string    `json:"last_action"`
	LastActor      string    `json:"last_actor"`
	UpdatedAt      time.Time `json:"updated_at"`
	Nodes          []Node    `json:"nodes"`
}

// Command represents a validated chaos command parsed from a GitHub Issue title.
type Command struct {
	Action string // "kill", "heal", "reset"
	Target string // "node-01".."node-05" (empty for reset)
}

var (
	validNodeRe  = regexp.MustCompile(`^node-0[1-5]$`)
	validActorRe = regexp.MustCompile(`[^a-zA-Z0-9-]`)
)

// DefaultCluster returns a fresh, healthy 5-node cluster.
func DefaultCluster(now time.Time) Cluster {
	return Cluster{
		Term:           1,
		Leader:         "node-01",
		QuorumSize:     3,
		EventsCount:    0,
		FaultsSurvived: 0,
		LastAction:     "bootstrapped 5-node Raft cluster",
		LastActor:      "SalomonAvila",
		UpdatedAt:      now.UTC(),
		Nodes: []Node{
			{ID: "node-01", Zone: "az-a", Alive: true},
			{ID: "node-02", Zone: "az-b", Alive: true},
			{ID: "node-03", Zone: "az-c", Alive: true},
			{ID: "node-04", Zone: "az-a", Alive: true},
			{ID: "node-05", Zone: "az-b", Alive: true},
		},
	}
}

// Load reads cluster state from a JSON file.
func Load(path string) (Cluster, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Cluster{}, err
	}
	var c Cluster
	if err := json.Unmarshal(raw, &c); err != nil {
		return Cluster{}, err
	}
	if c.QuorumSize == 0 {
		c.QuorumSize = len(c.Nodes)/2 + 1
	}
	return c, nil
}

// Save writes cluster state to a JSON file atomically formatted.
func Save(path string, c Cluster) error {
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

// ParseCommand strictly parses a GitHub Issue title into a Chaos Command.
// Accepted formats:
//   - chaos:kill:node-01 .. chaos:kill:node-05
//   - chaos:heal:node-01 .. chaos:heal:node-05
//   - chaos:reset
func ParseCommand(issueTitle string) (Command, error) {
	cleaned := strings.ToLower(strings.TrimSpace(issueTitle))
	parts := strings.Split(cleaned, ":")
	if len(parts) < 2 || parts[0] != "chaos" {
		return Command{}, fmt.Errorf("invalid command prefix; expected chaos:<action>[:<node>]")
	}

	switch parts[1] {
	case "reset":
		if len(parts) != 2 {
			return Command{}, fmt.Errorf("chaos:reset takes no target")
		}
		return Command{Action: "reset"}, nil
	case "kill", "heal":
		if len(parts) != 3 || !validNodeRe.MatchString(parts[2]) {
			return Command{}, fmt.Errorf("invalid target node; expected node-01 through node-05")
		}
		return Command{Action: parts[1], Target: parts[2]}, nil
	default:
		return Command{}, fmt.Errorf("unknown chaos action %q (allowed: kill, heal, reset)", parts[1])
	}
}

// SanitizeActor enforces strict GitHub username characters to prevent injection.
func SanitizeActor(actor string) string {
	s := validActorRe.ReplaceAllString(strings.TrimSpace(actor), "")
	if len(s) > 39 {
		s = s[:39]
	}
	if s == "" {
		return "anonymous"
	}
	return s
}

// AliveCount returns how many nodes are currently online.
func (c Cluster) AliveCount() int {
	n := 0
	for _, node := range c.Nodes {
		if node.Alive {
			n++
		}
	}
	return n
}

// HasQuorum returns true when alive nodes >= quorum size (3/5).
func (c Cluster) HasQuorum() bool {
	return c.AliveCount() >= c.QuorumSize
}

// StatusLabel returns HEALTHY, DEGRADED, or NO QUORUM.
func (c Cluster) StatusLabel() string {
	alive := c.AliveCount()
	switch {
	case alive == len(c.Nodes):
		return "HEALTHY"
	case alive >= c.QuorumSize:
		return "DEGRADED"
	default:
		return "NO QUORUM"
	}
}

// Apply mutates the cluster state according to cmd and returns a human-readable summary.
func (c *Cluster) Apply(cmd Command, actor string, now time.Time) string {
	safeActor := SanitizeActor(actor)
	c.UpdatedAt = now.UTC()
	c.LastActor = safeActor
	c.EventsCount++

	switch cmd.Action {
	case "reset":
		for i := range c.Nodes {
			c.Nodes[i].Alive = true
		}
		c.Term++
		c.Leader = c.Nodes[0].ID
		c.LastAction = "reset cluster (5/5 online)"
		return fmt.Sprintf("Term #%d: Cluster reset by @%s. All 5/5 nodes online; leader elected: `%s` (HEALTHY).", c.Term, safeActor, c.Leader)

	case "kill":
		idx := c.findNode(cmd.Target)
		if idx < 0 {
			return fmt.Sprintf("Unknown node `%s`.", cmd.Target)
		}
		if !c.Nodes[idx].Alive {
			c.LastAction = fmt.Sprintf("kill %s (already offline)", cmd.Target)
			return fmt.Sprintf("Term #%d: `%s` was already offline (requested by @%s). Quorum: %d/%d (%s).",
				c.Term, cmd.Target, safeActor, c.AliveCount(), len(c.Nodes), c.StatusLabel())
		}
		wasLeader := c.Leader == cmd.Target
		c.Nodes[idx].Alive = false
		alive := c.AliveCount()

		if alive < c.QuorumSize {
			c.Leader = ""
			c.LastAction = fmt.Sprintf("killed %s -> quorum lost (%d/5)", cmd.Target, alive)
			return fmt.Sprintf("Term #%d: `%s` killed by @%s. Only %d/5 nodes remain — **QUORUM LOST** (writes halted, read-only). Open a `chaos:heal` or `chaos:reset` issue to recover.",
				c.Term, cmd.Target, safeActor, alive)
		}

		c.FaultsSurvived++
		if wasLeader {
			c.Term++
			c.Leader = c.electNextLeader()
			c.LastAction = fmt.Sprintf("killed leader %s -> elected %s", cmd.Target, c.Leader)
			return fmt.Sprintf("Term #%d: Leader `%s` killed by @%s. Election triggered -> new leader `%s` elected! Quorum: %d/5 (%s).",
				c.Term, cmd.Target, safeActor, c.Leader, alive, c.StatusLabel())
		}
		c.LastAction = fmt.Sprintf("killed %s (%d/5 online)", cmd.Target, alive)
		return fmt.Sprintf("Term #%d: Follower `%s` killed by @%s. Leader `%s` remains in control. Quorum: %d/5 (%s).",
			c.Term, cmd.Target, safeActor, c.Leader, alive, c.StatusLabel())

	case "heal":
		idx := c.findNode(cmd.Target)
		if idx < 0 {
			return fmt.Sprintf("Unknown node `%s`.", cmd.Target)
		}
		if c.Nodes[idx].Alive {
			c.LastAction = fmt.Sprintf("heal %s (already online)", cmd.Target)
			return fmt.Sprintf("Term #%d: `%s` was already online (requested by @%s). Quorum: %d/%d (%s).",
				c.Term, cmd.Target, safeActor, c.AliveCount(), len(c.Nodes), c.StatusLabel())
		}
		hadQuorum := c.HasQuorum()
		c.Nodes[idx].Alive = true
		alive := c.AliveCount()

		if !hadQuorum && c.HasQuorum() {
			c.Term++
			c.Leader = c.electNextLeader()
			c.LastAction = fmt.Sprintf("healed %s -> quorum restored", cmd.Target)
			return fmt.Sprintf("Term #%d: `%s` recovered by @%s. **QUORUM RESTORED** (%d/5) -> new leader `%s` elected (%s).",
				c.Term, cmd.Target, safeActor, alive, c.Leader, c.StatusLabel())
		}
		c.LastAction = fmt.Sprintf("healed %s (%d/5 online)", cmd.Target, alive)
		return fmt.Sprintf("Term #%d: `%s` recovered by @%s. Quorum: %d/5 (%s).",
			c.Term, cmd.Target, safeActor, alive, c.StatusLabel())
	}

	return "No action taken."
}

func (c Cluster) findNode(id string) int {
	for i, n := range c.Nodes {
		if n.ID == id {
			return i
		}
	}
	return -1
}

func (c Cluster) electNextLeader() string {
	for _, n := range c.Nodes {
		if n.Alive {
			return n.ID
		}
	}
	return ""
}
