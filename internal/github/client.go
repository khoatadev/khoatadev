// Package github fetches aggregated profile statistics from the GitHub
// GraphQL API. Only aggregated numbers are ever returned; repository names
// and URLs are never read into memory structures that could be rendered.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// DefaultEndpoint is the public GitHub GraphQL endpoint.
const DefaultEndpoint = "https://api.github.com/graphql"

// ErrNoToken is returned when neither PROFILE_TOKEN nor GITHUB_TOKEN is set.
var ErrNoToken = errors.New("no GitHub token found: set PROFILE_TOKEN or GITHUB_TOKEN, or run with --offline")

// Language is one aggregated language entry.
type Language struct {
	Name    string
	Bytes   int64
	Percent float64
}

// Day is one calendar day of aggregated contribution count. It carries no
// repository-level data.
type Day struct {
	Date  time.Time // UTC midnight
	Count int
}

// GitHubStats holds aggregated, privacy-safe profile statistics.
type GitHubStats struct {
	TotalCommits    int
	TotalStars      int
	TotalRepos      int
	Followers       int
	CurrentStreak   int
	LongestStreak   int
	ActiveDays      int
	TopLanguages    []Language
	Days            []Day // contribution calendar, oldest to newest
	IncludesPrivate bool
	FetchedAt       time.Time
}

// Options controls aggregation.
type Options struct {
	Username         string
	TopLanguages     int
	ExcludeLanguages []string
}

// Client queries the GitHub GraphQL API.
type Client struct {
	Token      string
	Endpoint   string
	HTTPClient *http.Client
	Now        func() time.Time
}

// ResolveToken returns PROFILE_TOKEN, falling back to GITHUB_TOKEN.
func ResolveToken(getenv func(string) string) (string, error) {
	for _, k := range []string{"PROFILE_TOKEN", "GITHUB_TOKEN"} {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			return v, nil
		}
	}
	return "", ErrNoToken
}

// NewClient builds a client with a 15s HTTP timeout.
func NewClient(token string) *Client {
	return &Client{
		Token:      token,
		Endpoint:   DefaultEndpoint,
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
		Now:        time.Now,
	}
}

const query = `query($login: String!) {
  user(login: $login) {
    followers { totalCount }
    contributionsCollection {
      totalCommitContributions
      restrictedContributionsCount
      contributionCalendar {
        weeks { contributionDays { date contributionCount } }
      }
    }
    repositories(first: 100, ownerAffiliations: OWNER, isFork: false) {
      totalCount
      nodes {
        stargazerCount
        isPrivate
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges { size node { name } }
        }
      }
    }
  }
}`

type response struct {
	Data struct {
		User *struct {
			Followers struct {
				TotalCount int `json:"totalCount"`
			} `json:"followers"`
			Contributions struct {
				TotalCommitContributions     int `json:"totalCommitContributions"`
				RestrictedContributionsCount int `json:"restrictedContributionsCount"`
				Calendar                     struct {
					Weeks []struct {
						Days []day `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
			Repositories struct {
				TotalCount int `json:"totalCount"`
				Nodes      []struct {
					Stars     int  `json:"stargazerCount"`
					IsPrivate bool `json:"isPrivate"`
					Languages struct {
						Edges []struct {
							Size int64 `json:"size"`
							Node struct {
								Name string `json:"name"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"languages"`
				} `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type day struct {
	Date  string `json:"date"`
	Count int    `json:"contributionCount"`
}

// Fetch queries GitHub and aggregates stats for opts.Username.
func (c *Client) Fetch(ctx context.Context, opts Options) (*GitHubStats, error) {
	body, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": map[string]string{"login": opts.Username},
	})
	if err != nil {
		return nil, fmt.Errorf("encode graphql request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build graphql request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		// url.Error never contains headers, so the token cannot leak here.
		return nil, fmt.Errorf("github graphql request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github graphql: unexpected HTTP status %s", resp.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read graphql response: %w", err)
	}
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("decode graphql response: %w", err)
	}
	if len(r.Errors) > 0 {
		msgs := make([]string, 0, len(r.Errors))
		for _, e := range r.Errors {
			msgs = append(msgs, e.Message)
		}
		return nil, fmt.Errorf("github graphql errors: %s", strings.Join(msgs, "; "))
	}
	if r.Data.User == nil {
		return nil, fmt.Errorf("github user %q not found", opts.Username)
	}
	u := r.Data.User

	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	stats := &GitHubStats{
		TotalCommits: u.Contributions.TotalCommitContributions + u.Contributions.RestrictedContributionsCount,
		TotalRepos:   u.Repositories.TotalCount,
		Followers:    u.Followers.TotalCount,
		FetchedAt:    now().UTC(),
	}

	var days []day
	for _, w := range u.Contributions.Calendar.Weeks {
		days = append(days, w.Days...)
	}
	counts := make([]int, len(days))
	stats.Days = make([]Day, len(days))
	for i, d := range days {
		date, err := time.Parse("2006-01-02", d.Date)
		if err != nil {
			return nil, fmt.Errorf("parse contribution date %q: %w", d.Date, err)
		}
		counts[i] = d.Count
		stats.Days[i] = Day{Date: date.UTC(), Count: d.Count}
	}
	stats.CurrentStreak, stats.LongestStreak, stats.ActiveDays = Streaks(counts)

	bytesByLang := map[string]int64{}
	for _, repo := range u.Repositories.Nodes {
		stats.TotalStars += repo.Stars
		if repo.IsPrivate {
			stats.IncludesPrivate = true
		}
		for _, e := range repo.Languages.Edges {
			bytesByLang[e.Node.Name] += e.Size
		}
	}
	stats.TopLanguages = TopLanguages(bytesByLang, opts.ExcludeLanguages, opts.TopLanguages)
	return stats, nil
}

// Streaks computes current and longest streaks plus active days from daily
// contribution counts ordered oldest to newest. A trailing zero (today with no
// commit yet) does not break the current streak.
func Streaks(counts []int) (current, longest, active int) {
	run := 0
	for _, c := range counts {
		if c > 0 {
			active++
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	end := len(counts) - 1
	if end >= 0 && counts[end] == 0 {
		end--
	}
	for i := end; i >= 0 && counts[i] > 0; i-- {
		current++
	}
	return current, longest, active
}

// TopLanguages ranks languages by bytes, drops excluded names (case
// insensitive), computes percentages without dividing by zero, and keeps at
// most limit entries. Percentages are relative to all non-excluded bytes.
func TopLanguages(bytesByLang map[string]int64, exclude []string, limit int) []Language {
	skip := map[string]bool{}
	for _, e := range exclude {
		skip[strings.ToLower(strings.TrimSpace(e))] = true
	}
	var total int64
	langs := make([]Language, 0, len(bytesByLang))
	for name, b := range bytesByLang {
		if skip[strings.ToLower(name)] || b <= 0 {
			continue
		}
		total += b
		langs = append(langs, Language{Name: name, Bytes: b})
	}
	if total == 0 {
		return nil
	}
	for i := range langs {
		langs[i].Percent = float64(langs[i].Bytes) * 100 / float64(total)
	}
	sort.Slice(langs, func(i, j int) bool {
		if langs[i].Bytes != langs[j].Bytes {
			return langs[i].Bytes > langs[j].Bytes
		}
		return langs[i].Name < langs[j].Name
	})
	if limit > 0 && len(langs) > limit {
		langs = langs[:limit]
	}
	return langs
}

// offlineDays is the length of the deterministic fixture calendar (53 weeks).
const offlineDays = 371

// offlineCalendar builds deterministic sample contribution days ending at
// end (UTC midnight): a formula-based mix of zero days and small counts with
// a single clear peak. No
// randomness, so repeated runs produce identical output.
func offlineCalendar(end time.Time) []Day {
	const peakIndex = 300
	days := make([]Day, offlineDays)
	for i := range days {
		date := end.AddDate(0, 0, i-(offlineDays-1))
		count := 0
		switch {
		case i == peakIndex:
			count = 30
		case (i*7+i/5)%4 == 0, i%11 == 3:
			count = 0
		default:
			count = 1 + (i*i+3*i)%9
		}
		days[i] = Day{Date: date, Count: count}
	}
	return days
}

// OfflineFixture returns deterministic sample stats for --offline mode.
func OfflineFixture() *GitHubStats {
	fetchedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &GitHubStats{
		TotalCommits:  1234,
		TotalStars:    56,
		TotalRepos:    21,
		Followers:     42,
		CurrentStreak: 7,
		LongestStreak: 31,
		ActiveDays:    210,
		TopLanguages: []Language{
			{Name: "Go", Bytes: 421000, Percent: 42.1},
			{Name: "TypeScript", Bytes: 300000, Percent: 30.0},
			{Name: "Shell", Bytes: 150000, Percent: 15.0},
			{Name: "Lua", Bytes: 80000, Percent: 8.0},
			{Name: "Python", Bytes: 49000, Percent: 4.9},
		},
		Days:      offlineCalendar(fetchedAt),
		FetchedAt: fetchedAt,
	}
}
