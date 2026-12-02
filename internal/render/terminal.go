package render

import (
	"fmt"
	"strings"

	gh "github.com/SalomonAvila/SalomonAvila/internal/github"
)

type workloadRow struct {
	Name    string
	Lang    string
	Runtime string
	Status  string
	DotCol  string
	Meta    string
}

// TerminalSVG renders the animated hero terminal SVG showing real workload telemetry.
func TerminalSVG(data *gh.ProfileData, t Theme) string {
	memtopMeta := "v0.2.0 · COPR"
	if data != nil && data.MemtopRelease != nil {
		memtopMeta = fmt.Sprintf("%s (%s)", data.MemtopRelease.TagName, data.MemtopRelease.PublishedAt.Format("2006-01-02"))
	}

	mrMeta := "Go · gRPC · K8s"
	if data != nil {
		if r, ok := data.RepoByName["distributedprocessing"]; ok && !r.PushedAt.IsZero() {
			mrMeta = "pushed " + r.PushedAt.Format("2006-01-02")
		}
	}

	ragMeta := "Qdrant · Ollama"
	if data != nil {
		if r, ok := data.RepoByName["rag"]; ok && !r.PushedAt.IsZero() {
			ragMeta = "pushed " + r.PushedAt.Format("2006-01-02")
		}
	}

	rows := []workloadRow{
		{Name: "memtop", Lang: "Rust", Runtime: "ratatui / COPR", Status: "Running", DotCol: t.Green, Meta: memtopMeta},
		{Name: "mapreduce-secop", Lang: "Go", Runtime: "gRPC / K8s", Status: "Running", DotCol: t.Green, Meta: mrMeta},
		{Name: "local-rag", Lang: "Python", Runtime: "Qdrant / Ollama", Status: "Running", DotCol: t.Green, Meta: ragMeta},
		{Name: "homelab-torre", Lang: "Ops", Runtime: "Fedora / Caddy", Status: "LAN-Only", DotCol: t.Cyan, Meta: "12c · 31G · GTX1660S"},
		{Name: "acm-javeriana", Lang: "Org", Runtime: "Next / API / CLI", Status: "Active", DotCol: t.Accent, Meta: "President · TA (4x)"},
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 322" width="860" height="322" role="img" aria-labelledby="term-title term-desc">
<title id="term-title">Salomon Avila — Systems Engineering Terminal</title>
<desc id="term-desc">Animated terminal running kubectl get workloads and memtop summary for Salomon Avila's distributed systems, Rust/Go tooling, and homelab workloads.</desc>
<style>
  .mono { font-family: %s; }
  .sans { font-family: %s; }
  .cursor { animation: blink 1.05s steps(1,end) infinite; }
  .pulse  { animation: pulse 2.4s ease-in-out infinite; }
  .bar1   { animation: meter1 4.2s ease-in-out infinite; transform-origin: 76px 287px; }
  .bar2   { animation: meter2 5.1s ease-in-out infinite; transform-origin: 292px 287px; }
  .scan   { animation: sweep 7.5s ease-in-out infinite; }
  @keyframes blink  { 0%%,49%% { opacity: 1; } 50%%,100%% { opacity: 0; } }
  @keyframes pulse  { 0%%,100%% { opacity: 1; } 50%% { opacity: 0.35; } }
  @keyframes meter1 { 0%%,100%% { transform: scaleX(0.76); } 50%% { transform: scaleX(0.95); } }
  @keyframes meter2 { 0%%,100%% { transform: scaleX(0.68); } 50%% { transform: scaleX(0.88); } }
  @keyframes sweep  {
    0%%,100%% { transform: translateY(0px); opacity: 0.08; }
    20%%      { transform: translateY(21px); opacity: 0.08; }
    40%%      { transform: translateY(42px); opacity: 0.08; }
    60%%      { transform: translateY(63px); opacity: 0.08; }
    80%%      { transform: translateY(84px); opacity: 0.08; }
  }
  @media (prefers-reduced-motion: reduce) {
    .cursor,.pulse,.bar1,.bar2,.scan { animation: none; }
  }
</style>
`, monoFont, sansFont))

	// Outer window frame
	b.WriteString(fmt.Sprintf(`
<rect x="0.5" y="0.5" width="859" height="321" rx="10" fill="%s" stroke="%s" stroke-width="1"/>
<path d="M1 10.5 Q1 1 10.5 1 H849.5 Q859 1 859 10.5 V38 H1 Z" fill="%s"/>
<line x1="1" y1="38" x2="859" y2="38" stroke="%s" stroke-width="1"/>
`, t.Canvas, t.Border, t.Surface, t.Border))

	// Window dots + titlebar
	b.WriteString(fmt.Sprintf(`
<circle cx="22" cy="19.5" r="5" fill="%s" opacity="0.85"/>
<circle cx="38" cy="19.5" r="5" fill="%s" opacity="0.85"/>
<circle cx="54" cy="19.5" r="5" fill="%s" opacity="0.85"/>
<text x="74" y="24" class="mono" font-size="12" fill="%s">salomon@torre:~/systems — kubectl · memtop</text>
<rect x="708" y="9" width="134" height="20" rx="4" fill="%s" stroke="%s" stroke-width="1"/>
<text x="775" y="23" text-anchor="middle" class="mono" font-size="11" fill="%s">BOGOTÁ · UTC-5</text>
`, t.Red, t.Amber, t.Green, t.TextMuted, t.Canvas, t.Border, t.TextMuted))

	// Identity banner line inside terminal
	b.WriteString(fmt.Sprintf(`
<text x="24" y="65" class="mono" font-size="13" font-weight="700" fill="%s">SALOMON AVILA</text>
<text x="148" y="65" class="mono" font-size="12" fill="%s">:: distributed systems · infrastructure · rust / go · homelab</text>
<line x1="24" y1="76" x2="836" y2="76" stroke="%s" stroke-width="1" stroke-dasharray="3 3"/>
`, t.Text, t.Accent, t.BorderSub))

	// Command 1
	b.WriteString(fmt.Sprintf(`
<g>
  <text x="24" y="99" class="mono" font-size="12.5" fill="%s">salomon@torre</text>
  <text x="122" y="99" class="mono" font-size="12.5" fill="%s">:</text>
  <text x="130" y="99" class="mono" font-size="12.5" fill="%s">~$</text>
  <text x="152" y="99" class="mono" font-size="12.5" fill="%s">kubectl get workloads -n salomon -o wide</text>
</g>
`, t.Green, t.TextMuted, t.Accent, t.Text))

	// Table header + animated subtle row selection bar (htop/memtop feel)
	b.WriteString(fmt.Sprintf(`
<g>
  <text x="24"  y="124" class="mono" font-size="11" font-weight="700" fill="%s">WORKLOAD</text>
  <text x="196" y="124" class="mono" font-size="11" font-weight="700" fill="%s">LANG</text>
  <text x="278" y="124" class="mono" font-size="11" font-weight="700" fill="%s">RUNTIME</text>
  <text x="456" y="124" class="mono" font-size="11" font-weight="700" fill="%s">STATUS</text>
  <text x="588" y="124" class="mono" font-size="11" font-weight="700" fill="%s">RELEASE / SYNC</text>
</g>
<rect x="18" y="132" width="824" height="19" rx="3" fill="%s" opacity="0.08" class="scan"/>
`, t.TextDim, t.TextDim, t.TextDim, t.TextDim, t.TextDim, t.Accent))

	// Workload rows
	for i, row := range rows {
		y := 146 + i*21
		b.WriteString(fmt.Sprintf(`
<g>
  <text x="24"  y="%d" class="mono" font-size="12.5" font-weight="600" fill="%s">%s</text>
  <text x="196" y="%d" class="mono" font-size="12" fill="%s">%s</text>
  <text x="278" y="%d" class="mono" font-size="12" fill="%s">%s</text>
  <circle cx="461" cy="%d" r="3.5" fill="%s" class="pulse"/>
  <text x="472" y="%d" class="mono" font-size="12" fill="%s">%s</text>
  <text x="588" y="%d" class="mono" font-size="12" fill="%s">%s</text>
</g>
`,
			y, t.Text, esc(row.Name),
			y, t.Amber, esc(row.Lang),
			y, t.TextMuted, esc(row.Runtime),
			y-4, row.DotCol,
			y, row.DotCol, esc(row.Status),
			y, t.TextMuted, esc(row.Meta),
		))
	}

	// Bottom memtop summary strip
	b.WriteString(fmt.Sprintf(`
<line x1="24" y1="248" x2="836" y2="248" stroke="%s" stroke-width="1"/>
<g>
  <text x="24" y="268" class="mono" font-size="12" fill="%s">salomon@torre</text>
  <text x="122" y="268" class="mono" font-size="12" fill="%s">:~$</text>
  <text x="150" y="268" class="mono" font-size="12" fill="%s">memtop --tagline</text>
  <text x="282" y="268" class="mono" font-size="12" fill="%s">"I build systems that keep running when nodes don't."</text>

  <rect x="24" y="280" width="812" height="24" rx="5" fill="%s" stroke="%s" stroke-width="1"/>
  <text x="36" y="296" class="mono" font-size="11" font-weight="700" fill="%s">LOAD</text>
  <rect x="76" y="287" width="110" height="9" rx="2" fill="%s"/>
  <rect x="76" y="287" width="88" height="9" rx="2" fill="%s" class="bar1"/>

  <text x="206" y="296" class="mono" font-size="11" font-weight="700" fill="%s">RELIABILITY</text>
  <rect x="292" y="287" width="110" height="9" rx="2" fill="%s"/>
  <rect x="292" y="287" width="96" height="9" rx="2" fill="%s" class="bar2"/>

  <text x="424" y="296" class="mono" font-size="11" fill="%s">self-hosted · zero external card APIs</text>
  <rect x="816" y="286" width="8" height="12" rx="1" fill="%s" class="cursor"/>
</g>
</svg>
`, t.BorderSub,
		t.Green, t.Accent, t.Text, t.Cyan,
		t.Surface, t.BorderSub,
		t.TextMuted, t.BorderSub, t.Green,
		t.TextMuted, t.BorderSub, t.Accent,
		t.TextMuted, t.Accent,
	))

	return b.String()
}
