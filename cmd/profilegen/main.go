package main

import (
	"context"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SalomonAvila/SalomonAvila/internal/chaos"
	gh "github.com/SalomonAvila/SalomonAvila/internal/github"
	"github.com/SalomonAvila/SalomonAvila/internal/readme"
	"github.com/SalomonAvila/SalomonAvila/internal/render"
)

func main() {
	if len(os.Args) < 2 {
		if err := runSync(nil); err != nil {
			fatal(err)
		}
		return
	}

	switch os.Args[1] {
	case "sync":
		if err := runSync(os.Args[2:]); err != nil {
			fatal(err)
		}
	case "chaos":
		if err := runChaos(os.Args[2:]); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "usage: profilegen <sync|chaos> [flags]\n")
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

func runSync(args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	user := fs.String("user", "SalomonAvila", "GitHub username")
	readmePath := fs.String("readme", "README.md", "Path to README.md")
	assetsDir := fs.String("assets", "assets", "Output directory for main-branch SVGs")
	contribDir := fs.String("contrib-dir", "dist-output", "Output directory for 3D contribution SVGs (output branch)")
	clusterPath := fs.String("cluster-state", "state/cluster.json", "Path to Raft cluster JSON state")
	if err := fs.Parse(args); err != nil {
		return err
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GH_TOKEN")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	client := gh.NewClient(*user, token)
	data, err := client.FetchProfile(ctx)
	if err != nil {
		return fmt.Errorf("fetch GitHub profile: %w", err)
	}

	cluster, err := chaos.Load(*clusterPath)
	if err != nil {
		cluster = chaos.DefaultCluster(data.SyncedAt)
	}

	if err := os.MkdirAll(*assetsDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(*contribDir, 0o755); err != nil {
		return err
	}

	// Render dark & light SVG assets.
	files := map[string]string{
		filepath.Join(*assetsDir, "terminal-dark.svg"):   render.TerminalSVG(data, render.DarkTheme),
		filepath.Join(*assetsDir, "terminal-light.svg"):  render.TerminalSVG(data, render.LightTheme),
		filepath.Join(*assetsDir, "stats-dark.svg"):      render.StatsSVG(data, render.DarkTheme),
		filepath.Join(*assetsDir, "stats-light.svg"):     render.StatsSVG(data, render.LightTheme),
		filepath.Join(*assetsDir, "cluster-dark.svg"):    render.ClusterSVG(cluster, render.DarkTheme),
		filepath.Join(*assetsDir, "cluster-light.svg"):   render.ClusterSVG(cluster, render.LightTheme),
		filepath.Join(*contribDir, "contrib-3d-dark.svg"):  render.Contrib3DSVG(data, render.DarkTheme),
		filepath.Join(*contribDir, "contrib-3d-light.svg"): render.Contrib3DSVG(data, render.LightTheme),
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	// Update README marker sections.
	sections := map[string]string{
		"memtop":   formatMemtopSection(data),
		"now":      formatNowSection(data),
		"activity": formatActivitySection(data),
		"chaos":    formatChaosSection(cluster, *user),
	}
	if err := readme.UpdateFile(*readmePath, sections); err != nil {
		return fmt.Errorf("update README: %w", err)
	}

	fmt.Printf("synced %s: %d contributions, %d public repos, %d recent activity items\n",
		data.Username, data.TotalContributions, data.PublicRepoCount, len(data.RecentActivity))
	return nil
}

func runChaos(args []string) error {
	fs := flag.NewFlagSet("chaos", flag.ContinueOnError)
	title := fs.String("title", "", "GitHub issue title")
	actor := fs.String("actor", "anonymous", "GitHub username who opened the issue")
	user := fs.String("user", "SalomonAvila", "Repository owner")
	readmePath := fs.String("readme", "README.md", "Path to README.md")
	assetsDir := fs.String("assets", "assets", "Output directory for cluster SVGs")
	clusterPath := fs.String("cluster-state", "state/cluster.json", "Path to Raft cluster JSON state")
	commentOut := fs.String("comment-out", "", "Optional file path to write the issue reply comment")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cmd, err := chaos.ParseCommand(*title)
	if err != nil {
		return err
	}

	cluster, err := chaos.Load(*clusterPath)
	if err != nil {
		cluster = chaos.DefaultCluster(time.Now().UTC())
	}

	reply := cluster.Apply(cmd, *actor, time.Now().UTC())

	if err := chaos.Save(*clusterPath, cluster); err != nil {
		return fmt.Errorf("save cluster state: %w", err)
	}
	if err := os.MkdirAll(*assetsDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*assetsDir, "cluster-dark.svg"), []byte(render.ClusterSVG(cluster, render.DarkTheme)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*assetsDir, "cluster-light.svg"), []byte(render.ClusterSVG(cluster, render.LightTheme)), 0o644); err != nil {
		return err
	}

	if err := readme.UpdateFile(*readmePath, map[string]string{
		"chaos": formatChaosSection(cluster, *user),
	}); err != nil {
		return fmt.Errorf("update README chaos section: %w", err)
	}

	if *commentOut != "" {
		body := fmt.Sprintf("%s\n\n_View the updated cluster topology on the [profile README](https://github.com/%s)._", reply, *user)
		if err := os.WriteFile(*commentOut, []byte(body), 0o644); err != nil {
			return err
		}
	}

	fmt.Println(reply)
	return nil
}

func formatMemtopSection(data *gh.ProfileData) string {
	if data == nil || data.MemtopRelease == nil {
		return "- **Latest release:** [`memtop`](https://github.com/SalomonAvila/memtop/releases) · Fedora COPR (`dnf install memtop`)"
	}
	rel := data.MemtopRelease
	dateStr := rel.PublishedAt.Format("2006-01-02")
	countNote := ""
	if data.MemtopReleaseCount > 0 {
		countNote = fmt.Sprintf(" · %d tagged releases", data.MemtopReleaseCount)
	}
	return fmt.Sprintf("- **Latest release:** [`%s`](%s) (%s)%s · static musl `x86_64`/`aarch64` + Fedora COPR (`dnf install memtop`)",
		rel.TagName, rel.URL, dateStr, countNote)
}

func formatNowSection(data *gh.ProfileData) string {
	if data == nil || len(data.RecentFocusRepos) == 0 {
		return "_No recent public pushes recorded._"
	}
	var parts []string
	for _, r := range data.RecentFocusRepos {
		lang := ""
		if r.Language != "" {
			lang = fmt.Sprintf(" (`%s`)", r.Language)
		}
		parts = append(parts, fmt.Sprintf("[`%s`](%s)%s — pushed `%s`",
			r.Name, r.URL, lang, r.PushedAt.Format("2006-01-02")))
	}
	return fmt.Sprintf("Recently active in public repos: %s.", strings.Join(parts, " · "))
}

func formatActivitySection(data *gh.ProfileData) string {
	if data == nil || len(data.RecentActivity) == 0 {
		return "_No recent public activity available._"
	}
	var b strings.Builder
	b.WriteString("| Date | Type | Repository | Event |\n")
	b.WriteString("|---|---|---|---|\n")
	for _, item := range data.RecentActivity {
		dateStr := item.Timestamp.Format("2006-01-02")
		badge := "`" + item.Kind + "`"
		detail := strings.ReplaceAll(item.Detail, "|", "\\|")
		b.WriteString(fmt.Sprintf("| `%s` | %s | [`%s`](%s) | [%s](%s) |\n",
			dateStr, badge, item.Repo, item.RepoURL, detail, item.URL))
	}
	b.WriteString(fmt.Sprintf("\n<sub>Last synced `%s` by `cmd/profilegen` (public repositories only).</sub>",
		data.SyncedAt.Format("2006-01-02 15:04 UTC")))
	return b.String()
}

func formatChaosSection(c chaos.Cluster, owner string) string {
	repoURL := fmt.Sprintf("https://github.com/%s/%s", owner, owner)
	var b strings.Builder
	b.WriteString("| Node | Zone | State | Inject / Recover |\n")
	b.WriteString("|---|---|---|---|\n")

	for _, n := range c.Nodes {
		state := "● Follower"
		if !n.Alive {
			state = "✕ Offline"
		} else if n.ID == c.Leader && c.HasQuorum() {
			state = "★ **Leader**"
		} else if !c.HasQuorum() {
			state = "▲ Candidate (no quorum)"
		}

		var actionLink string
		if n.Alive {
			title := url.QueryEscape("chaos:kill:" + n.ID)
			body := url.QueryEscape("Click **Create** to inject a fault on " + n.ID + ". GitHub Actions will re-run Raft leader election, update the profile README, and close this issue automatically.")
			actionLink = fmt.Sprintf("[⚡ Kill `%s`](%s/issues/new?title=%s&body=%s)", n.ID, repoURL, title, body)
		} else {
			title := url.QueryEscape("chaos:heal:" + n.ID)
			body := url.QueryEscape("Click **Create** to recover " + n.ID + ". GitHub Actions will update the Raft cluster state in the README and close this issue automatically.")
			actionLink = fmt.Sprintf("[🔧 Heal `%s`](%s/issues/new?title=%s&body=%s)", n.ID, repoURL, title, body)
		}

		b.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %s |\n", n.ID, n.Zone, state, actionLink))
	}

	resetTitle := url.QueryEscape("chaos:reset")
	resetBody := url.QueryEscape("Click **Create** to reset all 5 Raft nodes back to HEALTHY.")
	b.WriteString(fmt.Sprintf(
		"\n**Cluster status:** `%s` (`%d/%d` online · quorum requires `%d`) · **Term:** `#%d` · **Last event:** `%s` by `@%s` · [🔄 Reset cluster](%s/issues/new?title=%s&body=%s)",
		c.StatusLabel(), c.AliveCount(), len(c.Nodes), c.QuorumSize, c.Term,
		strings.ReplaceAll(c.LastAction, "`", ""), c.LastActor,
		repoURL, resetTitle, resetBody,
	))
	return b.String()
}
