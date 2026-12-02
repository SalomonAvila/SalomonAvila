package render

import (
	"fmt"
	"strings"

	gh "github.com/SalomonAvila/SalomonAvila/internal/github"
)

// StatsSVG renders a custom TUI-styled GitHub telemetry dashboard (no third-party services).
func StatsSVG(data *gh.ProfileData, t Theme) string {
	syncDate := "N/A"
	totalContribs := 0
	totalCommits := 0
	totalPRs := 0
	publicRepos := 0
	totalStars := 0
	curStreak := 0
	maxStreak := 0
	memtopTag := "v0.2.0"
	var langs []gh.LanguageStat

	if data != nil {
		syncDate = data.SyncedAt.Format("2006-01-02 UTC")
		totalContribs = data.TotalContributions
		totalCommits = data.TotalCommits
		totalPRs = data.TotalPRs
		publicRepos = data.PublicRepoCount
		totalStars = data.TotalStars
		curStreak = data.CurrentStreak
		maxStreak = data.LongestStreak
		langs = data.Languages
		if data.MemtopRelease != nil {
			memtopTag = data.MemtopRelease.TagName
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 236" width="860" height="236" role="img" aria-labelledby="stats-title stats-desc">
<title id="stats-title">Salomon Avila — GitHub Systems Telemetry</title>
<desc id="stats-desc">Self-generated GitHub stats card showing %d yearly contributions, %d commits, %d pull requests, %d public repositories, and language distribution.</desc>
<style>
  .mono { font-family: %s; }
  .sans { font-family: %s; }
</style>
<defs>
  <clipPath id="lang-bar-clip">
    <rect x="448" y="80" width="380" height="12" rx="6"/>
  </clipPath>
</defs>

<rect x="0.5" y="0.5" width="859" height="235" rx="10" fill="%s" stroke="%s" stroke-width="1"/>
<path d="M1 10.5 Q1 1 10.5 1 H849.5 Q859 1 859 10.5 V34 H1 Z" fill="%s"/>
<line x1="1" y1="34" x2="859" y2="34" stroke="%s" stroke-width="1"/>

<circle cx="20" cy="17.5" r="4" fill="%s"/>
<text x="32" y="21.5" class="mono" font-size="11.5" font-weight="700" fill="%s">TELEMETRY // GITHUB PUBLIC GRAPHQL</text>
<text x="840" y="21.5" text-anchor="end" class="mono" font-size="11" fill="%s">synced %s</text>
`, totalContribs, totalCommits, totalPRs, publicRepos,
		monoFont, sansFont,
		t.Canvas, t.Border, t.Surface, t.Border,
		t.Green, t.Text, t.TextMuted, esc(syncDate)))

	// Left 2x2 metric grid
	type metricTile struct {
		x, y   int
		label  string
		value  string
		sub    string
		accent string
	}
	tiles := []metricTile{
		{20, 48, "CONTRIBUTIONS (1Y)", formatInt(totalContribs), "public calendar total", t.Green},
		{226, 48, "COMMITS / PRS", fmt.Sprintf("%s / %s", formatInt(totalCommits), formatInt(totalPRs)), "rolling 12 months", t.Accent},
		{20, 136, "PUBLIC REPOS", formatInt(publicRepos), fmt.Sprintf("non-fork · %d stars", totalStars), t.Cyan},
		{226, 136, "STREAK (CUR / MAX)", fmt.Sprintf("%dd / %dd", curStreak, maxStreak), "computed from calendar", t.Amber},
	}

	for _, m := range tiles {
		b.WriteString(fmt.Sprintf(`
<rect x="%d" y="%d" width="194" height="78" rx="7" fill="%s" stroke="%s" stroke-width="1"/>
<rect x="%d" y="%d" width="3" height="48" rx="1.5" fill="%s"/>
<text x="%d" y="%d" class="mono" font-size="10" font-weight="700" fill="%s">%s</text>
<text x="%d" y="%d" class="mono" font-size="22" font-weight="700" fill="%s">%s</text>
<text x="%d" y="%d" class="mono" font-size="10" fill="%s">%s</text>
`,
			m.x, m.y, t.Surface, t.BorderSub,
			m.x+10, m.y+15, m.accent,
			m.x+22, m.y+23, t.TextMuted, esc(m.label),
			m.x+22, m.y+50, t.Text, esc(m.value),
			m.x+22, m.y+67, t.TextDim, esc(m.sub),
		))
	}

	// Right language panel
	b.WriteString(fmt.Sprintf(`
<rect x="434" y="48" width="406" height="166" rx="7" fill="%s" stroke="%s" stroke-width="1"/>
<text x="448" y="69" class="mono" font-size="10.5" font-weight="700" fill="%s">LANGUAGE MIX // PUBLIC NON-FORK REPOS</text>
<rect x="448" y="80" width="380" height="12" rx="6" fill="%s"/>
<g clip-path="url(#lang-bar-clip)">
`, t.Surface, t.BorderSub, t.TextMuted, t.BorderSub))

	curX := 448.0
	totalBarW := 380.0
	for i, l := range langs {
		w := (l.Percent / 100.0) * totalBarW
		if i == len(langs)-1 {
			w = (448.0 + totalBarW) - curX
		}
		if w < 1 {
			w = 1
		}
		b.WriteString(fmt.Sprintf(`  <rect x="%.2f" y="80" width="%.2f" height="12" fill="%s"/>`+"\n", curX, w+0.5, esc(l.Color)))
		curX += w
	}
	b.WriteString("</g>\n")

	// Legend 2 columns x 4 rows (shows top 8 languages including Rust, Python, Go)
	for i, l := range langs {
		if i >= 8 {
			break
		}
		col := i % 2
		row := i / 2
		lx := 450 + col*194
		ly := 112 + row*19
		b.WriteString(fmt.Sprintf(`
<circle cx="%d" cy="%d" r="4" fill="%s"/>
<text x="%d" y="%d" class="mono" font-size="11" font-weight="600" fill="%s">%s</text>
<text x="%d" y="%d" text-anchor="end" class="mono" font-size="10.5" fill="%s">%.1f%%</text>
`,
			lx+4, ly-4, esc(l.Color),
			lx+15, ly, t.Text, esc(truncateText(l.Name, 14)),
			lx+180, ly, t.TextMuted, l.Percent,
		))
	}

	// Footer strip inside right panel
	b.WriteString(fmt.Sprintf(`
<line x1="448" y1="189" x2="828" y2="189" stroke="%s" stroke-width="1"/>
<text x="448" y="204" class="mono" font-size="10.5" fill="%s">latest release: memtop %s</text>
<text x="828" y="204" text-anchor="end" class="mono" font-size="10.5" fill="%s">generated by cmd/profilegen</text>
</svg>
`, t.BorderSub, t.TextMuted, esc(memtopTag), t.TextDim))

	return b.String()
}
