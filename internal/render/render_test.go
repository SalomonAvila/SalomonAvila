package render

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/SalomonAvila/SalomonAvila/internal/chaos"
	gh "github.com/SalomonAvila/SalomonAvila/internal/github"
)

func sampleProfile() *gh.ProfileData {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	weeks := make([][]gh.ContributionDay, 52)
	for w := 0; w < 52; w++ {
		days := make([]gh.ContributionDay, 7)
		for d := 0; d < 7; d++ {
			days[d] = gh.ContributionDay{
				Date:  now.AddDate(0, 0, -(52-w)*7+d).Format("2006-01-02"),
				Count: (w*3 + d*5) % 13,
			}
		}
		weeks[w] = days
	}
	return &gh.ProfileData{
		Username:           "SalomonAvila",
		SyncedAt:           now,
		TotalContributions: 1217,
		TotalCommits:       743,
		TotalPRs:           94,
		PublicRepoCount:    36,
		TotalStars:         4,
		CurrentStreak:      3,
		LongestStreak:      19,
		PeakDay:            gh.ContributionDay{Date: "2026-11-08", Count: 28},
		CalendarWeeks:      weeks,
		Languages: []gh.LanguageStat{
			{Name: "Go", Color: "#00ADD8", Bytes: 120000, Percent: 34.0},
			{Name: "Rust", Color: "#dea584", Bytes: 90000, Percent: 26.0},
			{Name: "Python", Color: "#3572A5", Bytes: 70000, Percent: 20.0},
			{Name: "C++", Color: "#f34b7d", Bytes: 40000, Percent: 12.0},
			{Name: "TypeScript", Color: "#3178c6", Bytes: 28000, Percent: 8.0},
		},
		RepoByName: map[string]gh.PublicRepo{
			"distributedprocessing": {Name: "DistributedProcessing", PushedAt: now},
			"rag":                   {Name: "RAG", PushedAt: now},
		},
		MemtopRelease: &gh.ReleaseInfo{
			Repo:        "SalomonAvila/memtop",
			TagName:     "v0.2.0",
			PublishedAt: now,
		},
	}
}

func assertValidXML(t *testing.T, name, svg string) {
	t.Helper()
	if !strings.HasPrefix(strings.TrimSpace(svg), "<svg") {
		t.Fatalf("%s does not start with <svg", name)
	}
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := dec.Token(); err != nil {
			if err.Error() == "EOF" {
				return
			}
			t.Fatalf("%s invalid XML: %v", name, err)
		}
	}
}

func TestAllSVGsValidXML(t *testing.T) {
	p := sampleProfile()
	c := chaos.DefaultCluster(p.SyncedAt)

	for _, th := range []Theme{DarkTheme, LightTheme} {
		assertValidXML(t, "terminal-"+th.Name, TerminalSVG(p, th))
		assertValidXML(t, "stats-"+th.Name, StatsSVG(p, th))
		assertValidXML(t, "contrib3d-"+th.Name, Contrib3DSVG(p, th))
		assertValidXML(t, "cluster-"+th.Name, ClusterSVG(c, th))
	}
}
