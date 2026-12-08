package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const buildsBody = `{"data":[
 {"id":9,"patch_message_id":"abc@example.com","branch_name":"t42_3","topic_id":42,
  "image_tag":"ghcr.io/hackorum-dev/postgres-patch:t42","hackorum_url":"https://hackorum.dev/ci/topics/42",
  "github_branch_url":"x","api_url":"https://hackorum.dev/api/v1/branches/9"},
 {"id":8,"patch_message_id":"abd@example.com","branch_name":"t42_2","topic_id":42,
  "image_tag":"ghcr.io/hackorum-dev/postgres-patch:t42","hackorum_url":"https://hackorum.dev/ci/topics/42",
  "github_branch_url":"x","api_url":"https://hackorum.dev/api/v1/branches/8"}]}`

const hackorumBody = `{"data":[
 {"id":9,"status":"applied","failure_stage":null,"superseded":false,"ci_status":"tests_failed",
  "latest_run":{"status":"tests_failed","tests_total":312,"failed_tests":["regress/foo","isolation/bar"],
   "image_pull_ref":"ghcr.io/hackorum-dev/postgres-patch@sha256:abc123","github_url":"y"}},
 {"id":8,"status":"failed","failure_stage":"apply","superseded":true,"ci_status":null,"latest_run":null},
 {"id":7,"status":"applied","superseded":true,"ci_status":"success","latest_run":null}],
 "next_cursor":null}`

type hkRequest struct {
	query, auth, ua string
}

// stubHackorum points the CLI at a stub hackorum.dev that answers status
// with body, recording each request.
func stubHackorum(t *testing.T, status int, body string) *[]hkRequest {
	t.Helper()
	var reqs []hkRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/branches" {
			t.Errorf("hackorum path = %q", r.URL.Path)
		}
		reqs = append(reqs, hkRequest{r.URL.RawQuery, r.Header.Get("Authorization"), r.Header.Get("User-Agent")})
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	orig := hackorumBaseURL
	hackorumBaseURL = srv.URL
	t.Cleanup(func() { hackorumBaseURL = orig })
	t.Setenv("HACKORUM_TOKEN", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	return &reqs
}

func TestMessagesBuildsLive(t *testing.T) {
	reqs := stubHackorum(t, 200, hackorumBody)
	var path, out string
	stderr := captureStderr(t, func() {
		path, _, out = runStub(t, buildsBody, "messages", "builds", "abc@example.com")
	})
	if !strings.HasSuffix(path, "/thread/builds") {
		t.Errorf("path = %q", path)
	}
	// One request for the one distinct topic, anonymous.
	if len(*reqs) != 1 {
		t.Fatalf("hackorum requests = %d, want 1", len(*reqs))
	}
	r := (*reqs)[0]
	if r.query != "current=false&limit=200&topic=42" || r.auth != "" || !strings.HasPrefix(r.ua, "lantern/") {
		t.Errorf("hackorum request = %+v", r)
	}
	for _, want := range []string{"BRANCH", "APPLY", "CI", "TESTS", "IMAGE",
		"t42_3", "tests_failed", "312 (2 failed)", "postgres-patch@sha256:abc123",
		"t42_2", "failed (apply), superseded", "postgres-patch:t42",
		"t42_3 failed:", "  - regress/foo", "  - isolation/bar"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(stderr, "# CI page: https://hackorum.dev/ci/topics/42") {
		t.Errorf("stderr = %q", stderr)
	}
	t.Log("\n" + out)
}

func TestMessagesBuildsSendsHackorumToken(t *testing.T) {
	reqs := stubHackorum(t, 200, hackorumBody)
	t.Setenv("HACKORUM_TOKEN", "hk_secret")
	captureStderr(t, func() { runStub(t, buildsBody, "messages", "builds", "abc@example.com") })
	if len(*reqs) != 1 || (*reqs)[0].auth != "Bearer hk_secret" {
		t.Errorf("hackorum requests = %+v", *reqs)
	}
}

func TestMessagesBuildsNoLive(t *testing.T) {
	reqs := stubHackorum(t, 200, hackorumBody)
	var out string
	captureStderr(t, func() {
		_, _, out = runStub(t, buildsBody, "messages", "builds", "abc@example.com", "--no-live")
	})
	if len(*reqs) != 0 {
		t.Errorf("--no-live called hackorum %d times", len(*reqs))
	}
	for _, want := range []string{"PATCH MESSAGE", "IMAGE TAG", "t42_3", "abd@example.com", "postgres-patch:t42"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "APPLY") {
		t.Errorf("--no-live printed live columns:\n%s", out)
	}
}

func TestMessagesBuildsHackorumDownFallsBackToLinkage(t *testing.T) {
	for _, status := range []int{401, 429, 503} {
		stubHackorum(t, status, `{"error":"nope"}`)
		var out string
		stderr := captureStderr(t, func() {
			_, _, out = runStub(t, buildsBody, "messages", "builds", "abc@example.com")
		})
		if !strings.Contains(out, "PATCH MESSAGE") || !strings.Contains(out, "t42_2") {
			t.Errorf("status %d: output = %q", status, out)
		}
		if !strings.Contains(stderr, fmt.Sprintf("live status unavailable (hackorum.dev answered HTTP %d)", status)) {
			t.Errorf("status %d: stderr = %q", status, stderr)
		}
	}
}

func TestMessagesBuildsJSON(t *testing.T) {
	stubHackorum(t, 200, hackorumBody)
	var out string
	captureStderr(t, func() {
		_, _, out = runStub(t, buildsBody, "messages", "builds", "abc@example.com", "--json")
	})
	var got struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(got.Data) != 2 || got.Data[0]["branch_name"] != "t42_3" || got.Data[0]["api_url"] == nil {
		t.Fatalf("rows = %v", got.Data)
	}
	hk, ok := got.Data[0]["hackorum"].(map[string]any)
	if !ok || hk["ci_status"] != "tests_failed" {
		t.Errorf("hackorum = %v", got.Data[0]["hackorum"])
	}

	// Hackorum down: every hackorum key is null.
	stubHackorum(t, 503, "")
	captureStderr(t, func() {
		_, _, out = runStub(t, buildsBody, "messages", "builds", "abc@example.com", "--json")
	})
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	for _, row := range got.Data {
		if v, ok := row["hackorum"]; !ok || v != nil {
			t.Errorf("hackorum = %v, want null", v)
		}
	}
}

func TestMessagesBuildsEmpty(t *testing.T) {
	reqs := stubHackorum(t, 200, hackorumBody)
	var out string
	captureStderr(t, func() {
		_, _, out = runStub(t, `{"data":[]}`, "messages", "builds", "abc@example.com")
	})
	if out != "" || len(*reqs) != 0 {
		t.Errorf("empty stdout = %q, hackorum requests = %d", out, len(*reqs))
	}
}
