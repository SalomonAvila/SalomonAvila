package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	graphQLEndpoint = "https://api.github.com/graphql"
	restBaseURL     = "https://api.github.com"
)

// Explicit defense-in-depth denylist of private repository names (lowercase).
// In addition, every owned repo is strictly verified against GraphQL privacy: PUBLIC.
var privateDenylist = map[string]bool{
	"homelab":           true,
	"monitor":           true,
	"gestortareas":      true,
	"transcriptor":      true,
	"calculadoracostos": true,
	"buyit-scraper":     true,
	"cv":                true,
	"proyecto2ia":       true,
	"fitjourney":        true,
	"botbatracios":      true,
	"competencia":       true,
	"chatbot-pruebas":   true,
	"lucius-site":       true,
	"lucius-landing":    true,
}

// Client queries GitHub REST and GraphQL APIs using stdlib net/http only.
type Client struct {
	Token      string
	Username   string
	HTTPClient *http.Client
}

// NewClient creates a GitHub API client.
func NewClient(username, token string) *Client {
	return &Client{
		Token:    token,
		Username: username,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// ContributionDay represents one day in the GitHub contribution calendar.
type ContributionDay struct {
	Date  string
	Count int
}

// LanguageStat represents aggregated language byte share across public repos.
type LanguageStat struct {
	Name    string
	Color   string
	Bytes   int64
	Percent float64
}

// PublicRepo summarizes a verified public owned repository.
type PublicRepo struct {
	Name        string
	URL         string
	Description string
	Stars       int
	Forks       int
	PushedAt    time.Time
	Language    string
	LangColor   string
}

// MergedPR summarizes a merged public pull request.
type MergedPR struct {
	Title    string
	URL      string
	Repo     string
	MergedAt time.Time
}

// ReleaseInfo summarizes a repository release.
type ReleaseInfo struct {
	Repo        string
	TagName     string
	Name        string
	URL         string
	PublishedAt time.Time
}

// ActivityItem is a unified recent public event entry.
type ActivityItem struct {
	Kind      string // "PR", "RELEASE", "PUSH"
	Repo      string
	RepoURL   string
	Detail    string
	URL       string
	Timestamp time.Time
}

// ProfileData holds all verified public GitHub telemetry for README & SVG generation.
type ProfileData struct {
	Username           string
	SyncedAt           time.Time
	TotalContributions int
	TotalCommits       int
	TotalPRs           int
	TotalIssues        int
	PublicRepoCount    int
	TotalStars         int
	CurrentStreak      int
	LongestStreak      int
	PeakDay            ContributionDay
	CalendarWeeks      [][]ContributionDay
	Languages          []LanguageStat
	PublicRepos        []PublicRepo
	RepoByName         map[string]PublicRepo
	MemtopRelease      *ReleaseInfo
	MemtopReleaseCount int
	RecentMergedPRs    []MergedPR
	RecentActivity     []ActivityItem
	RecentFocusRepos   []PublicRepo
}

// FetchProfile collects verified public profile metrics, calendar, repos, releases, and activity.
func (c *Client) FetchProfile(ctx context.Context) (*ProfileData, error) {
	gqlData, err := c.fetchGraphQL(ctx)
	if err != nil {
		return nil, fmt.Errorf("graphql query: %w", err)
	}

	data := &ProfileData{
		Username:           c.Username,
		SyncedAt:           time.Now().UTC(),
		TotalContributions: gqlData.User.ContributionsCollection.ContributionCalendar.TotalContributions,
		TotalCommits:       gqlData.User.ContributionsCollection.TotalCommitContributions,
		TotalPRs:           gqlData.User.ContributionsCollection.TotalPullRequestContributions,
		TotalIssues:        gqlData.User.ContributionsCollection.TotalIssueContributions,
		PublicRepoCount:    gqlData.User.Repositories.TotalCount,
		RepoByName:         make(map[string]PublicRepo),
	}

	// Build calendar & compute streaks and peak day.
	var flatDays []ContributionDay
	for _, w := range gqlData.User.ContributionsCollection.ContributionCalendar.Weeks {
		week := make([]ContributionDay, 0, len(w.ContributionDays))
		for _, d := range w.ContributionDays {
			day := ContributionDay{Date: d.Date, Count: d.ContributionCount}
			week = append(week, day)
			flatDays = append(flatDays, day)
			if day.Count > data.PeakDay.Count {
				data.PeakDay = day
			}
		}
		if len(week) > 0 {
			data.CalendarWeeks = append(data.CalendarWeeks, week)
		}
	}
	data.CurrentStreak, data.LongestStreak = computeStreaks(flatDays)

	// Collect verified public owned repos and aggregate language bytes.
	langBytes := make(map[string]int64)
	langColors := make(map[string]string)
	publicOwnedSet := make(map[string]bool)

	for _, r := range gqlData.User.Repositories.Nodes {
		if isDeniedRepo(r.Name) {
			continue
		}
		publicOwnedSet[strings.ToLower(r.Name)] = true

		pushedAt, _ := time.Parse(time.RFC3339, r.PushedAt)
		pr := PublicRepo{
			Name:        r.Name,
			URL:         r.URL,
			Description: strings.TrimSpace(r.Description),
			Stars:       r.StargazerCount,
			Forks:       r.ForkCount,
			PushedAt:    pushedAt,
		}
		if r.PrimaryLanguage != nil {
			pr.Language = r.PrimaryLanguage.Name
			pr.LangColor = r.PrimaryLanguage.Color
		}
		data.TotalStars += r.StargazerCount
		data.PublicRepos = append(data.PublicRepos, pr)
		data.RepoByName[strings.ToLower(r.Name)] = pr

		// Exclude the profile repo itself from language stats.
		if strings.EqualFold(r.Name, c.Username) {
			continue
		}
		for _, edge := range r.Languages.Edges {
			name := edge.Node.Name
			if name == "" || edge.Size <= 0 {
				continue
			}
			// Skip notebook JSON blobs and raw HTML/CSS templates that skew systems language mix.
			if name == "Jupyter Notebook" || name == "HTML" || name == "CSS" || name == "ShaderLab" || name == "HLSL" {
				continue
			}
			langBytes[name] += edge.Size
			if edge.Node.Color != "" {
				langColors[name] = edge.Node.Color
			}
		}
	}
	data.Languages = rankLanguages(langBytes, langColors, 8)

	// Recent focus repos: top 3 recently pushed public owned repos (excluding profile repo).
	for _, r := range data.PublicRepos {
		if strings.EqualFold(r.Name, c.Username) {
			continue
		}
		data.RecentFocusRepos = append(data.RecentFocusRepos, r)
		if len(data.RecentFocusRepos) >= 3 {
			break
		}
	}

	// Merged public PRs.
	for _, pr := range gqlData.User.PullRequests.Nodes {
		if pr.Repository.IsPrivate {
			continue
		}
		if isDeniedRepoFull(pr.Repository.NameWithOwner) {
			continue
		}
		// Double-check owned repos against verified public set.
		if !isAllowedRepo(pr.Repository.NameWithOwner, c.Username, publicOwnedSet) {
			continue
		}
		mergedAt, _ := time.Parse(time.RFC3339, pr.MergedAt)
		data.RecentMergedPRs = append(data.RecentMergedPRs, MergedPR{
			Title:    strings.TrimSpace(pr.Title),
			URL:      pr.URL,
			Repo:     pr.Repository.NameWithOwner,
			MergedAt: mergedAt,
		})
	}

	// Fetch memtop releases via REST.
	if releases, err := c.fetchReleases(ctx, c.Username, "memtop"); err == nil && len(releases) > 0 {
		data.MemtopRelease = &releases[0]
		data.MemtopReleaseCount = len(releases)
	}

	// Build unified recent public activity (releases + merged PRs + recent public pushes).
	data.RecentActivity = c.buildRecentActivity(ctx, data, publicOwnedSet)

	return data, nil
}

func (c *Client) buildRecentActivity(ctx context.Context, data *ProfileData, publicOwnedSet map[string]bool) []ActivityItem {
	var items []ActivityItem
	seen := make(map[string]bool)

	if data.MemtopRelease != nil {
		key := "rel:" + data.MemtopRelease.Repo + ":" + data.MemtopRelease.TagName
		seen[key] = true
		items = append(items, ActivityItem{
			Kind:      "RELEASE",
			Repo:      data.MemtopRelease.Repo,
			RepoURL:   "https://github.com/" + data.MemtopRelease.Repo,
			Detail:    fmt.Sprintf("published %s", data.MemtopRelease.TagName),
			URL:       data.MemtopRelease.URL,
			Timestamp: data.MemtopRelease.PublishedAt,
		})
	}

	// Add up to 2 latest merged PRs so releases and pushes stay balanced in the 7-row feed.
	prCount := 0
	for _, pr := range data.RecentMergedPRs {
		if prCount >= 2 {
			break
		}
		title := truncate(pr.Title, 64)
		items = append(items, ActivityItem{
			Kind:      "PR",
			Repo:      pr.Repo,
			RepoURL:   "https://github.com/" + pr.Repo,
			Detail:    fmt.Sprintf("merged: %s", title),
			URL:       pr.URL,
			Timestamp: pr.MergedAt,
		})
		prCount++
	}

	// Add recent public pushes from verified public repos (excluding profile repo & private repos).
	if events, err := c.fetchPublicEvents(ctx); err == nil {
		pushRepos := make(map[string]bool)
		pushCount := 0
		for _, ev := range events {
			if ev.Type != "PushEvent" {
				continue
			}
			repoFull := ev.Repo.Name
			if strings.EqualFold(repoFull, c.Username+"/"+c.Username) {
				continue
			}
			if !isAllowedRepo(repoFull, c.Username, publicOwnedSet) {
				continue
			}
			if pushRepos[repoFull] {
				continue
			}
			pushRepos[repoFull] = true
			ts, _ := time.Parse(time.RFC3339, ev.CreatedAt)
			detail := "pushed commits"
			if ev.Payload.Size > 1 {
				detail = fmt.Sprintf("pushed %d commits", ev.Payload.Size)
			} else if ev.Payload.Size == 1 {
				detail = "pushed 1 commit"
			}
			items = append(items, ActivityItem{
				Kind:      "PUSH",
				Repo:      repoFull,
				RepoURL:   "https://github.com/" + repoFull,
				Detail:    detail,
				URL:       "https://github.com/" + repoFull + "/commits",
				Timestamp: ts,
			})
			pushCount++
			if pushCount >= 4 {
				break
			}
		}
	}

	// Fallback if public events window is empty: use most recently pushed verified public repos.
	if len(items) < 4 {
		for _, r := range data.RecentFocusRepos {
			repoFull := c.Username + "/" + r.Name
			key := "push:" + repoFull
			if seen[key] {
				continue
			}
			seen[key] = true
			items = append(items, ActivityItem{
				Kind:      "PUSH",
				Repo:      repoFull,
				RepoURL:   r.URL,
				Detail:    "updated repository",
				URL:       r.URL,
				Timestamp: r.PushedAt,
			})
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Timestamp.After(items[j].Timestamp)
	})
	if len(items) > 7 {
		items = items[:7]
	}
	return items
}

func isDeniedRepo(name string) bool {
	return privateDenylist[strings.ToLower(strings.TrimSpace(name))]
}

func isDeniedRepoFull(nameWithOwner string) bool {
	parts := strings.Split(nameWithOwner, "/")
	if len(parts) == 2 {
		return isDeniedRepo(parts[1])
	}
	return isDeniedRepo(nameWithOwner)
}

func isAllowedRepo(nameWithOwner, owner string, publicOwnedSet map[string]bool) bool {
	if isDeniedRepoFull(nameWithOwner) {
		return false
	}
	parts := strings.Split(nameWithOwner, "/")
	if len(parts) != 2 {
		return false
	}
	if strings.EqualFold(parts[0], owner) {
		return publicOwnedSet[strings.ToLower(parts[1])]
	}
	return true
}

func computeStreaks(days []ContributionDay) (current int, longest int) {
	if len(days) == 0 {
		return 0, 0
	}
	run := 0
	for _, d := range days {
		if d.Count > 0 {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	// Current streak: count backwards from the last day; if today is 0, allow yesterday to carry the active streak.
	i := len(days) - 1
	if i >= 0 && days[i].Count == 0 {
		i--
	}
	for i >= 0 && days[i].Count > 0 {
		current++
		i--
	}
	return current, longest
}

func rankLanguages(bytesByLang map[string]int64, colors map[string]string, limit int) []LanguageStat {
	var total int64
	for _, b := range bytesByLang {
		total += b
	}
	if total == 0 {
		return nil
	}
	stats := make([]LanguageStat, 0, len(bytesByLang))
	for name, b := range bytesByLang {
		col := colors[name]
		if col == "" {
			col = "#8b949e"
		}
		stats = append(stats, LanguageStat{
			Name:    name,
			Color:   col,
			Bytes:   b,
			Percent: float64(b) * 100.0 / float64(total),
		})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Bytes == stats[j].Bytes {
			return stats[i].Name < stats[j].Name
		}
		return stats[i].Bytes > stats[j].Bytes
	})
	if len(stats) > limit {
		top := stats[:limit-1]
		var otherBytes int64
		for _, s := range stats[limit-1:] {
			otherBytes += s.Bytes
		}
		top = append(top, LanguageStat{
			Name:    "Other",
			Color:   "#8b949e",
			Bytes:   otherBytes,
			Percent: float64(otherBytes) * 100.0 / float64(total),
		})
		return top
	}
	return stats
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

type graphQLResponse struct {
	Data struct {
		User struct {
			ContributionsCollection struct {
				TotalCommitContributions      int `json:"totalCommitContributions"`
				TotalPullRequestContributions int `json:"totalPullRequestContributions"`
				TotalIssueContributions       int `json:"totalIssueContributions"`
				TotalRepositoryContributions  int `json:"totalRepositoryContributions"`
				ContributionCalendar          struct {
					TotalContributions int `json:"totalContributions"`
					Weeks              []struct {
						ContributionDays []struct {
							Date              string `json:"date"`
							ContributionCount int    `json:"contributionCount"`
						} `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
			Repositories struct {
				TotalCount int `json:"totalCount"`
				Nodes      []struct {
					Name            string `json:"name"`
					URL             string `json:"url"`
					Description     string `json:"description"`
					StargazerCount  int    `json:"stargazerCount"`
					ForkCount       int    `json:"forkCount"`
					PushedAt        string `json:"pushedAt"`
					PrimaryLanguage *struct {
						Name  string `json:"name"`
						Color string `json:"color"`
					} `json:"primaryLanguage"`
					Languages struct {
						Edges []struct {
							Size int64 `json:"size"`
							Node struct {
								Name  string `json:"name"`
								Color string `json:"color"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"languages"`
				} `json:"nodes"`
			} `json:"repositories"`
			PullRequests struct {
				Nodes []struct {
					Title      string `json:"title"`
					URL        string `json:"url"`
					MergedAt   string `json:"mergedAt"`
					Repository struct {
						NameWithOwner string `json:"nameWithOwner"`
						IsPrivate     bool   `json:"isPrivate"`
					} `json:"repository"`
				} `json:"nodes"`
			} `json:"pullRequests"`
		} `json:"user"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *Client) fetchGraphQL(ctx context.Context) (*graphQLResponseData, error) {
	const query = `
query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      totalCommitContributions
      totalPullRequestContributions
      totalIssueContributions
      totalRepositoryContributions
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays {
            date
            contributionCount
          }
        }
      }
    }
    repositories(first: 100, ownerAffiliations: OWNER, privacy: PUBLIC, isFork: false, orderBy: {field: PUSHED_AT, direction: DESC}) {
      totalCount
      nodes {
        name
        url
        description
        stargazerCount
        forkCount
        pushedAt
        primaryLanguage {
          name
          color
        }
        languages(first: 8, orderBy: {field: SIZE, direction: DESC}) {
          edges {
            size
            node {
              name
              color
            }
          }
        }
      }
    }
    pullRequests(first: 20, states: MERGED, orderBy: {field: UPDATED_AT, direction: DESC}) {
      nodes {
        title
        url
        mergedAt
        repository {
          nameWithOwner
          isPrivate
        }
      }
    }
  }
}`
	payload, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": map[string]string{"login": c.Username},
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, graphQLEndpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	var parsed graphQLResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", parsed.Errors[0].Message)
	}
	return (*graphQLResponseData)(&parsed.Data), nil
}

type graphQLResponseData struct {
	User struct {
		ContributionsCollection struct {
			TotalCommitContributions      int `json:"totalCommitContributions"`
			TotalPullRequestContributions int `json:"totalPullRequestContributions"`
			TotalIssueContributions       int `json:"totalIssueContributions"`
			TotalRepositoryContributions  int `json:"totalRepositoryContributions"`
			ContributionCalendar          struct {
				TotalContributions int `json:"totalContributions"`
				Weeks              []struct {
					ContributionDays []struct {
						Date              string `json:"date"`
						ContributionCount int    `json:"contributionCount"`
					} `json:"contributionDays"`
				} `json:"weeks"`
			} `json:"contributionCalendar"`
		} `json:"contributionsCollection"`
		Repositories struct {
			TotalCount int `json:"totalCount"`
			Nodes      []struct {
				Name            string `json:"name"`
				URL             string `json:"url"`
				Description     string `json:"description"`
				StargazerCount  int    `json:"stargazerCount"`
				ForkCount       int    `json:"forkCount"`
				PushedAt        string `json:"pushedAt"`
				PrimaryLanguage *struct {
					Name  string `json:"name"`
					Color string `json:"color"`
				} `json:"primaryLanguage"`
				Languages struct {
					Edges []struct {
						Size int64 `json:"size"`
						Node struct {
							Name  string `json:"name"`
							Color string `json:"color"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"languages"`
			} `json:"nodes"`
		} `json:"repositories"`
		PullRequests struct {
			Nodes []struct {
				Title      string `json:"title"`
				URL        string `json:"url"`
				MergedAt   string `json:"mergedAt"`
				Repository struct {
					NameWithOwner string `json:"nameWithOwner"`
					IsPrivate     bool   `json:"isPrivate"`
				} `json:"repository"`
			} `json:"nodes"`
		} `json:"pullRequests"`
	} `json:"user"`
}

func (c *Client) fetchReleases(ctx context.Context, owner, repo string) ([]ReleaseInfo, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/releases?per_page=10", restBaseURL, owner, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("releases status %d", resp.StatusCode)
	}

	var raw []struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Draft       bool   `json:"draft"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	var out []ReleaseInfo
	for _, r := range raw {
		if r.Draft {
			continue
		}
		ts, _ := time.Parse(time.RFC3339, r.PublishedAt)
		out = append(out, ReleaseInfo{
			Repo:        owner + "/" + repo,
			TagName:     r.TagName,
			Name:        r.Name,
			URL:         r.HTMLURL,
			PublishedAt: ts,
		})
	}
	return out, nil
}

type publicEvent struct {
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Repo      struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload struct {
		Size int `json:"size"`
	} `json:"payload"`
}

func (c *Client) fetchPublicEvents(ctx context.Context) ([]publicEvent, error) {
	url := fmt.Sprintf("%s/users/%s/events/public?per_page=50", restBaseURL, c.Username)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("events status %d", resp.StatusCode)
	}
	var events []publicEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, err
	}
	return events, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "SalomonAvila-profilegen/1.0")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
}
