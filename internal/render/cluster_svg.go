package render

import (
	"fmt"
	"strings"

	"github.com/SalomonAvila/SalomonAvila/internal/chaos"
)

type point struct{ x, y float64 }

// ClusterSVG renders the live 5-node Raft quorum topology for the interactive Chaos Monkey section.
func ClusterSVG(c chaos.Cluster, t Theme) string {
	// 5-node pentagon coordinates in the left canvas (x: 20..530, y: 46..226).
	coords := []point{
		{275, 76},  // node-01 (top)
		{445, 118}, // node-02 (upper right)
		{382, 198}, // node-03 (lower right)
		{168, 198}, // node-04 (lower left)
		{105, 118}, // node-05 (upper left)
	}

	status := c.StatusLabel()
	statusCol := t.Green
	switch status {
	case "DEGRADED":
		statusCol = t.Amber
	case "NO QUORUM":
		statusCol = t.Red
	}

	leaderIdx := -1
	for i, n := range c.Nodes {
		if n.ID == c.Leader && n.Alive {
			leaderIdx = i
			break
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 242" width="860" height="242" role="img" aria-labelledby="chaos-title chaos-desc">
<title id="chaos-title">Interactive 5-Node Raft Cluster — %s (%d/5 online)</title>
<desc id="chaos-desc">Live Raft consensus cluster controlled via GitHub Issues. Term %d, leader %s, status %s, %d of %d nodes online.</desc>
<style>
  .mono { font-family: %s; }
  .hb   { stroke-dasharray: 6 6; animation: flow 1.6s linear infinite; }
  .led  { animation: pulse 2s ease-in-out infinite; }
  @keyframes flow  { from { stroke-dashoffset: 24; } to { stroke-dashoffset: 0; } }
  @keyframes pulse { 0%%,100%% { opacity: 1; } 50%% { opacity: 0.35; } }
  @media (prefers-reduced-motion: reduce) { .hb, .led { animation: none; } }
</style>

<rect x="0.5" y="0.5" width="859" height="241" rx="10" fill="%s" stroke="%s" stroke-width="1"/>
<path d="M1 10.5 Q1 1 10.5 1 H849.5 Q859 1 859 10.5 V34 H1 Z" fill="%s"/>
<line x1="1" y1="34" x2="859" y2="34" stroke="%s" stroke-width="1"/>

<circle cx="20" cy="17.5" r="4" fill="%s" class="led"/>
<text x="32" y="21.5" class="mono" font-size="11.5" font-weight="700" fill="%s">CHAOS MONKEY // 5-NODE RAFT QUORUM SIMULATOR</text>
<text x="840" y="21.5" text-anchor="end" class="mono" font-size="11" fill="%s">TERM #%d · %d/%d ONLINE</text>
`,
		esc(status), c.AliveCount(),
		c.Term, esc(displayLeader(c.Leader)), esc(status), c.AliveCount(), len(c.Nodes),
		monoFont,
		t.Canvas, t.Border, t.Surface, t.Border,
		statusCol, t.Text, t.TextMuted, c.Term, c.AliveCount(), len(c.Nodes),
	))

	// Topology backdrop box on left
	b.WriteString(fmt.Sprintf(`<rect x="18" y="46" width="514" height="182" rx="7" fill="%s" stroke="%s" stroke-width="1"/>`+"\n", t.Surface, t.BorderSub))

	// Draw mesh links first so nodes render cleanly on top.
	for i := 0; i < len(c.Nodes) && i < len(coords); i++ {
		for j := i + 1; j < len(c.Nodes) && j < len(coords); j++ {
			p1, p2 := coords[i], coords[j]
			bothAlive := c.Nodes[i].Alive && c.Nodes[j].Alive
			isHeartbeat := c.HasQuorum() && bothAlive && (i == leaderIdx || j == leaderIdx)

			if isHeartbeat {
				b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1.8" opacity="0.85" class="hb"/>`+"\n",
					p1.x, p1.y, p2.x, p2.y, t.Accent))
			} else if bothAlive {
				b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1" opacity="0.65"/>`+"\n",
					p1.x, p1.y, p2.x, p2.y, t.Border))
			} else {
				b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1" stroke-dasharray="3 4" opacity="0.35"/>`+"\n",
					p1.x, p1.y, p2.x, p2.y, t.Red))
			}
		}
	}

	// Draw nodes
	for i, n := range c.Nodes {
		if i >= len(coords) {
			break
		}
		p := coords[i]
		nw, nh := 118.0, 44.0
		nx, ny := p.x-nw/2, p.y-nh/2

		isLeader := n.Alive && n.ID == c.Leader && c.HasQuorum()
		borderCol := t.Border
		strokeDash := ""
		ledCol := t.Green
		roleText := "FOLLOWER"
		roleCol := t.TextMuted
		fillCol := t.Canvas

		if isLeader {
			borderCol = t.Accent
			ledCol = t.Accent
			roleText = "★ LEADER"
			roleCol = t.Accent
		} else if !n.Alive {
			borderCol = t.Red
			strokeDash = ` stroke-dasharray="4 3"`
			ledCol = t.Red
			roleText = "✕ OFFLINE"
			roleCol = t.Red
			fillCol = t.SurfaceAlt
		} else if !c.HasQuorum() {
			borderCol = t.Amber
			ledCol = t.Amber
			roleText = "CANDIDATE"
			roleCol = t.Amber
		}

		ledClass := ""
		if n.Alive {
			ledClass = ` class="led"`
		}

		b.WriteString(fmt.Sprintf(`
<g>
  <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" fill="%s" stroke="%s" stroke-width="1.4"%s/>
  <circle cx="%.1f" cy="%.1f" r="3.5" fill="%s"%s/>
  <text x="%.1f" y="%.1f" class="mono" font-size="11.5" font-weight="700" fill="%s">%s</text>
  <text x="%.1f" y="%.1f" text-anchor="end" class="mono" font-size="9.5" fill="%s">%s</text>
  <text x="%.1f" y="%.1f" class="mono" font-size="10" font-weight="600" fill="%s">%s</text>
</g>
`,
			nx, ny, nw, nh, fillCol, borderCol, strokeDash,
			nx+12, ny+15, ledCol, ledClass,
			nx+21, ny+19, t.Text, esc(n.ID),
			nx+nw-8, ny+18, t.TextDim, esc(n.Zone),
			nx+12, ny+35, roleCol, esc(roleText),
		))
	}

	// Control plane panel on right (x: 546..842)
	b.WriteString(fmt.Sprintf(`
<rect x="546" y="46" width="296" height="182" rx="7" fill="%s" stroke="%s" stroke-width="1"/>
<rect x="560" y="58" width="268" height="26" rx="5" fill="%s" stroke="%s" stroke-width="1"/>
<circle cx="574" cy="71" r="4" fill="%s" class="led"/>
<text x="586" y="75" class="mono" font-size="11.5" font-weight="700" fill="%s">STATE: %s (%d/5)</text>
`, t.Surface, t.BorderSub, t.Canvas, statusCol, statusCol, statusCol, esc(status), c.AliveCount()))

	// Key-value telemetry rows
	kvRows := [][2]string{
		{"LEADER", displayLeader(c.Leader)},
		{"QUORUM", fmt.Sprintf("%d / %d required", c.QuorumSize, len(c.Nodes))},
		{"FAULTS SURVIVED", fmt.Sprintf("%d (%d total ops)", c.FaultsSurvived, c.EventsCount)},
		{"LAST ACTOR", "@" + c.LastActor},
		{"LAST EVENT", truncateText(c.LastAction, 24)},
	}
	for i, kv := range kvRows {
		y := 107 + i*22
		valCol := t.Text
		if i == 0 && c.Leader == "" {
			valCol = t.Red
		} else if i == 3 {
			valCol = t.Accent
		}
		b.WriteString(fmt.Sprintf(`
<text x="562" y="%d" class="mono" font-size="10.5" fill="%s">%s</text>
<text x="826" y="%d" text-anchor="end" class="mono" font-size="10.5" font-weight="600" fill="%s">%s</text>
`, y, t.TextMuted, esc(kv[0]), y, valCol, esc(kv[1])))
	}

	b.WriteString(fmt.Sprintf(`
<line x1="560" y1="205" x2="826" y2="205" stroke="%s" stroke-width="1"/>
<text x="562" y="220" class="mono" font-size="9.5" fill="%s">click an issue link below to inject faults</text>
</svg>
`, t.BorderSub, t.TextDim))

	return b.String()
}

func displayLeader(leader string) string {
	if leader == "" {
		return "NONE (READ-ONLY)"
	}
	return leader
}
