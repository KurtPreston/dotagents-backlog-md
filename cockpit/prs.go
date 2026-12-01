package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PRPoller caches GitHub PR states for references found on open Backlog tasks.
type PRPoller struct {
	accounts    map[string]string
	shepherdURL string

	mu        sync.RWMutex
	cache     map[string]PRInfo
	updatedAt *time.Time
	tokens    map[string]string
}

// NewPRPoller creates a poller configured with optional GitHub account mappings and PR Shepherd URL.
func NewPRPoller(accounts map[string]string, shepherdURL string) *PRPoller {
	return &PRPoller{
		accounts:    accounts,
		shepherdURL: strings.TrimRight(shepherdURL, "/"),
		cache:       map[string]PRInfo{},
		tokens:      map[string]string{},
	}
}

// Snapshot returns a copy of the cached PR statuses and last refresh time.
func (p *PRPoller) Snapshot() (map[string]PRInfo, *time.Time) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make(map[string]PRInfo, len(p.cache))
	for k, v := range p.cache {
		out[k] = v
	}
	return out, p.updatedAt
}

// Refresh polls PR status for all GitHub PR URLs referenced by non-Done tasks.
func (p *PRPoller) Refresh(ctx context.Context, tasks []Task) {
	// Collect unique PR URLs from non-Done tasks
	urls := map[string]prCoord{}
	for _, t := range tasks {
		if t.Status == "Done" {
			continue
		}
		for _, ref := range t.References {
			if coord, ok := parsePRURL(ref); ok {
				urls[ref] = coord
			}
		}
	}
	if len(urls) == 0 {
		return
	}

	// Pull live status from PR Shepherd first when configured
	shepherdByKey := p.fetchShepherdPRs(ctx)

	// Fill from PR Shepherd cache or fall back to gh CLI
	next := make(map[string]PRInfo, len(urls))
	for url, coord := range urls {
		key := fmt.Sprintf("%s#%d", coord.Repo, coord.Number)
		if info, ok := shepherdByKey[key]; ok {
			info.URL = url
			next[url] = info
			continue
		}
		if info, err := p.fetchViaGH(ctx, url, coord); err == nil {
			next[url] = info
		}
	}

	now := time.Now().UTC()
	p.mu.Lock()
	for k, v := range next {
		p.cache[k] = v
	}
	p.updatedAt = &now
	p.mu.Unlock()
}

type prCoord struct {
	Owner  string
	Repo   string
	Number int
}

// parsePRURL parses https://github.com/OWNER/REPO/pull/N into its coordinates.
func parsePRURL(raw string) (prCoord, bool) {
	m := prURLPattern.FindStringSubmatch(raw)
	if m == nil {
		return prCoord{}, false
	}
	num, err := strconv.Atoi(m[3])
	if err != nil {
		return prCoord{}, false
	}
	return prCoord{
		Owner:  m[1],
		Repo:   m[1] + "/" + m[2],
		Number: num,
	}, true
}

// fetchShepherdPRs queries PR Shepherd's local /api/prs endpoint when available.
func (p *PRPoller) fetchShepherdPRs(ctx context.Context) map[string]PRInfo {
	out := map[string]PRInfo{}
	if p.shepherdURL == "" {
		return out
	}

	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, p.shepherdURL+"/api/prs", nil)
	if err != nil {
		return out
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}

	var payload struct {
		PRs []struct {
			Repo   string `json:"repo"`
			Number int    `json:"number"`
			Title  string `json:"title"`
			State  string `json:"state"`
			Checks string `json:"checks"`
		} `json:"prs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return out
	}
	for _, pr := range payload.PRs {
		state := "OPEN"
		if strings.EqualFold(pr.State, "Merged") {
			state = "MERGED"
		} else if strings.EqualFold(pr.State, "Closed") {
			state = "CLOSED"
		}
		key := fmt.Sprintf("%s#%d", pr.Repo, pr.Number)
		out[key] = PRInfo{
			Repo:     pr.Repo,
			Number:   pr.Number,
			Title:    pr.Title,
			State:    state,
			IsDraft:  strings.EqualFold(pr.State, "Draft"),
			Checks:   pr.Checks,
			Shepherd: pr.State,
		}
	}
	return out
}

// fetchViaGH reads a single PR's state via `gh pr view`, choosing the owner's configured account.
func (p *PRPoller) fetchViaGH(ctx context.Context, url string, coord prCoord) (PRInfo, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		reqCtx,
		"gh", "pr", "view", strconv.Itoa(coord.Number),
		"-R", coord.Repo,
		"--json", "title,state,isDraft,updatedAt",
	)
	if token := p.tokenForOwner(reqCtx, coord.Owner); token != "" {
		cmd.Env = append(os.Environ(), "GH_TOKEN="+token)
	}
	raw, err := cmd.Output()
	if err != nil {
		return PRInfo{}, fmt.Errorf("gh pr view %s#%d: %w", coord.Repo, coord.Number, err)
	}

	var res struct {
		Title     string `json:"title"`
		State     string `json:"state"`
		IsDraft   bool   `json:"isDraft"`
		UpdatedAt string `json:"updatedAt"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return PRInfo{}, err
	}
	return PRInfo{
		URL:       url,
		Repo:      coord.Repo,
		Number:    coord.Number,
		Title:     res.Title,
		State:     res.State,
		IsDraft:   res.IsDraft,
		UpdatedAt: res.UpdatedAt,
	}, nil
}

// tokenForOwner resolves and caches the gh token for a mapped GitHub owner.
func (p *PRPoller) tokenForOwner(ctx context.Context, owner string) string {
	account := p.accounts[owner]
	if account == "" {
		return ""
	}
	p.mu.RLock()
	tok, ok := p.tokens[account]
	p.mu.RUnlock()
	if ok {
		return tok
	}

	out, err := exec.CommandContext(ctx, "gh", "auth", "token", "--user", account).Output()
	if err != nil {
		return ""
	}
	tok = strings.TrimSpace(string(out))
	p.mu.Lock()
	p.tokens[account] = tok
	p.mu.Unlock()
	return tok
}
