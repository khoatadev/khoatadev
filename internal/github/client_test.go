package github

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const privateRepoName = "secret-private-repo"

func dayJSON(date string, n int) string {
	b, _ := json.Marshal(map[string]any{"date": date, "contributionCount": n})
	return string(b)
}

func okBody(counts ...int) string {
	var days []string
	for i, c := range counts {
		days = append(days, dayJSON(time.Date(2026, 1, 1+i, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), c))
	}
	return `{"data":{"user":{
	 "followers":{"totalCount":9},
	 "contributionsCollection":{"totalCommitContributions":100,"restrictedContributionsCount":20,
	  "contributionCalendar":{"weeks":[{"contributionDays":[` + strings.Join(days, ",") + `]}]}},
	 "repositories":{"totalCount":2,"nodes":[
	  {"stargazerCount":3,"isPrivate":false,"languages":{"edges":[{"size":300,"node":{"name":"Go"}},{"size":100,"node":{"name":"HTML"}}]}},
	  {"stargazerCount":4,"isPrivate":true,"languages":{"edges":[{"size":100,"node":{"name":"Go"}}]}}
	 ]}}}}`
}

func newTestClient(srv *httptest.Server) *Client {
	c := NewClient("tok")
	c.Endpoint = srv.URL
	c.HTTPClient = srv.Client()
	c.Now = func() time.Time { return time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC) }
	return c
}

func TestFetchSuccess(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(okBody(0, 1, 1, 0, 1, 1, 1)))
	}))
	defer srv.Close()

	s, err := newTestClient(srv).Fetch(context.Background(), Options{Username: "u", TopLanguages: 5, ExcludeLanguages: []string{"html"}})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if s.TotalCommits != 120 || s.TotalStars != 7 || s.TotalRepos != 2 || s.Followers != 9 {
		t.Errorf("unexpected totals: %+v", s)
	}
	if s.CurrentStreak != 3 || s.LongestStreak != 3 || s.ActiveDays != 5 {
		t.Errorf("streaks = %d/%d active %d", s.CurrentStreak, s.LongestStreak, s.ActiveDays)
	}
	if !s.IncludesPrivate {
		t.Error("IncludesPrivate should be true")
	}
	if len(s.TopLanguages) != 1 || s.TopLanguages[0].Name != "Go" || s.TopLanguages[0].Percent != 100 {
		t.Errorf("languages = %+v", s.TopLanguages)
	}
}

func TestFetchErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"http 401", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }, "401"},
		{"http 500", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }, "500"},
		{"graphql errors", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"errors":[{"message":"rate limited"}]}`))
		}, "rate limited"},
		{"user missing", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"user":null}}`))
		}, "not found"},
		{"bad json", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("{")) }, "decode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()
			_, err := newTestClient(srv).Fetch(context.Background(), Options{Username: "u"})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "tok") && !strings.Contains(tt.want, "tok") {
				t.Errorf("error leaks token: %v", err)
			}
		})
	}
}

func TestResolveToken(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	tests := []struct {
		env     map[string]string
		want    string
		wantErr error
	}{
		{map[string]string{"PROFILE_TOKEN": "p", "GITHUB_TOKEN": "g"}, "p", nil},
		{map[string]string{"GITHUB_TOKEN": "g"}, "g", nil},
		{map[string]string{"PROFILE_TOKEN": "  ", "GITHUB_TOKEN": "g"}, "g", nil},
		{map[string]string{}, "", ErrNoToken},
	}
	for _, tt := range tests {
		got, err := ResolveToken(env(tt.env))
		if got != tt.want || !errors.Is(err, tt.wantErr) {
			t.Errorf("ResolveToken(%v) = %q, %v", tt.env, got, err)
		}
	}
}

func TestStreaks(t *testing.T) {
	tests := []struct {
		name                   string
		counts                 []int
		current, longest, days int
	}{
		{"empty", nil, 0, 0, 0},
		{"today zero continues from yesterday", []int{0, 2, 1, 3, 0}, 3, 3, 3},
		{"today active", []int{1, 0, 1, 1}, 2, 2, 3},
		{"broken yesterday", []int{1, 1, 1, 0, 0}, 0, 3, 3},
		{"all zero", []int{0, 0, 0}, 0, 0, 0},
		{"longest in past", []int{1, 1, 1, 1, 0, 1, 1}, 2, 4, 6},
	}
	for _, tt := range tests {
		c, l, a := Streaks(tt.counts)
		if c != tt.current || l != tt.longest || a != tt.days {
			t.Errorf("%s: got %d/%d/%d, want %d/%d/%d", tt.name, c, l, a, tt.current, tt.longest, tt.days)
		}
	}
}

func TestTopLanguages(t *testing.T) {
	if got := TopLanguages(nil, nil, 5); got != nil {
		t.Errorf("nil input = %+v", got)
	}
	if got := TopLanguages(map[string]int64{"Go": 0}, nil, 5); got != nil {
		t.Errorf("zero bytes must not divide by zero: %+v", got)
	}
	if got := TopLanguages(map[string]int64{"Go": 10}, []string{"GO"}, 5); got != nil {
		t.Errorf("all excluded = %+v", got)
	}
	got := TopLanguages(map[string]int64{"A": 50, "B": 30, "C": 20}, nil, 2)
	if len(got) != 2 || got[0].Name != "A" || got[0].Percent != 50 || got[1].Name != "B" {
		t.Errorf("ranking = %+v", got)
	}
}

func TestStatsNeverContainPrivateRepoNames(t *testing.T) {
	body := strings.Replace(okBody(1), `"stargazerCount":4,"isPrivate":true`, `"name":"`+privateRepoName+`","stargazerCount":4,"isPrivate":true`, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer srv.Close()
	s, err := newTestClient(srv).Fetch(context.Background(), Options{Username: "u", TopLanguages: 5})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), privateRepoName) {
		t.Errorf("stats leak private repo name: %s", b)
	}
}
