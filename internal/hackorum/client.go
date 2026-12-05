// Package hackorum is a minimal client for hackorum.dev's public API, used for
// live CI status. pgLantern stores only the linkage from a patch mail to its
// hackorum branch; the verdict, tests and image digest are fetched here, from
// hackorum directly, never proxied through pgLantern.
package hackorum

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is hackorum's public host.
const DefaultBaseURL = "https://hackorum.dev"

// maxPages bounds the per-topic listing (200 branches a page): a topic with
// more patchsets than this is far outside what any thread carries.
const maxPages = 5

type Client struct {
	BaseURL   string
	Token     string // the user's own hackorum token; optional
	UserAgent string
	HTTP      *http.Client
}

func New(baseURL, token, userAgent string) *Client {
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Token:     token,
		UserAgent: userAgent,
		HTTP:      &http.Client{Timeout: 30 * time.Second},
	}
}

// Run is the part of a branch's latest CI run the CLI renders.
type Run struct {
	Status       *string  `json:"status"`
	TestsTotal   *int     `json:"tests_total"`
	FailedTests  []string `json:"failed_tests"`
	ImagePullRef *string  `json:"image_pull_ref"`
	GithubURL    *string  `json:"github_url"`
}

// Branch is the part of a hackorum branch the CI table renders. Raw keeps the
// full object as hackorum sent it, for --json.
type Branch struct {
	ID           int     `json:"id"`
	Status       string  `json:"status"`
	FailureStage *string `json:"failure_stage"`
	CIStatus     *string `json:"ci_status"`
	Superseded   bool    `json:"superseded"`
	LatestRun    *Run    `json:"latest_run"`

	Raw json.RawMessage `json:"-"`
}

// Error is a non-2xx answer from hackorum.
type Error struct {
	Status int
}

func (e *Error) Error() string { return fmt.Sprintf("hackorum.dev answered HTTP %d", e.Status) }

type page struct {
	Data       []json.RawMessage `json:"data"`
	NextCursor *string           `json:"next_cursor"`
}

// TopicBranches lists every branch of a hackorum topic, superseded ones
// included, keyed by branch id. Requests are sequential.
func (c *Client) TopicBranches(topicID int) (map[int]Branch, error) {
	out := map[int]Branch{}
	q := url.Values{
		"topic":   {strconv.Itoa(topicID)},
		"current": {"false"},
		"limit":   {"200"},
	}
	for i := 0; i < maxPages; i++ {
		var p page
		if err := c.get("/api/v1/branches", q, &p); err != nil {
			return nil, err
		}
		for _, raw := range p.Data {
			var b Branch
			if err := json.Unmarshal(raw, &b); err != nil {
				return nil, fmt.Errorf("decoding hackorum branch: %w", err)
			}
			b.Raw = raw
			out[b.ID] = b
		}
		if p.NextCursor == nil || *p.NextCursor == "" {
			break
		}
		q.Set("cursor", *p.NextCursor)
	}
	return out, nil
}

func (c *Client) get(path string, q url.Values, v any) error {
	req, err := http.NewRequest(http.MethodGet, c.BaseURL+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &Error{Status: resp.StatusCode}
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decoding hackorum response: %w", err)
	}
	return nil
}
