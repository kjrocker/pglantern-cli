package cli

import (
	"strings"
	"testing"
)

const attGrepBody = `{"data":{"attachment_id":1234,"matches":[
 {"path":"src/x.c","hunk_header":"@@ -1,3 +1,4 @@ fn","old_line":null,"new_line":13,"sign":"+","text":"+foo();","before":[" a"],"after":[" b"]},
 {"path":null,"hunk_header":null,"old_line":null,"new_line":null,"sign":null,"text":"Subject: foo","before":[],"after":[]}]},
 "meta":{"match_count":2,"truncated":true}}`

func TestAttachmentsGrep(t *testing.T) {
	var out string
	var path, query string
	stderr := captureStderr(t, func() {
		path, query, out = runStub(t, attGrepBody, "attachments", "grep", "1234", "foo",
			"-i", "--path", "src/", "-C", "1", "--limit", "7")
	})
	if !strings.HasSuffix(path, "/attachments/1234/grep") {
		t.Errorf("path = %q", path)
	}
	for _, want := range []string{"q=foo", "ignore_case=true", "path=src%2F", "context=1", "limit=7"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q missing %q", query, want)
		}
	}
	for _, want := range []string{"src/x.c:@@ -1,3 +1,4 @@ fn", "src/x.c- a", "src/x.c:13:+foo();", "src/x.c- b", "(header)::Subject: foo"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(stderr, "truncated") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestAttachmentsGrepDefaultsSendOnlyPattern(t *testing.T) {
	_, query, _ := runStub(t, `{"data":{"attachment_id":1,"matches":[]},"meta":{"match_count":0,"truncated":false}}`,
		"attachments", "grep", "1", "x")
	if query != "q=x" {
		t.Errorf("query = %q", query)
	}
}

func TestAttachmentsGrepJSON(t *testing.T) {
	_, _, out := runStub(t, attGrepBody, "attachments", "grep", "1234", "foo", "--json")
	if !strings.Contains(out, `"attachment_id"`) || strings.Contains(out, "(header)") {
		t.Errorf("out = %s", out)
	}
}

func TestAttachmentsRawPath(t *testing.T) {
	_, query, _ := runStub(t, "diff", "attachments", "raw", "1234", "--path", "src/a.c")
	if query != "path=src%2Fa.c" {
		t.Errorf("query = %q", query)
	}
}

const patchGrepBody = `{"data":[{"series_version":2,"patches":[{"attachment_id":9,"filename":"v2-0001-foo.patch",
 "series_seq":1,"message_id":"<m@x>","sent_at":"2024-01-02T03:04:05Z","matches":[
 {"path":"a.c","hunk_header":null,"old_line":5,"new_line":null,"sign":"-","text":"-gone","before":[],"after":[]}]}]},
 {"series_version":null,"patches":[]}],
 "meta":{"scanned_patches":10,"skipped_patches":3,"scanned_bytes":2048,"oldest_scanned_sent_at":"2023-12-01T00:00:00Z","truncated":false}}`

func TestMessagesPatchGrep(t *testing.T) {
	var path, query, out string
	stderr := captureStderr(t, func() {
		path, query, out = runStub(t, patchGrepBody, "messages", "patch-grep", "<a/b@example.com>", "gone",
			"--version", "2", "-i")
	})
	if !strings.Contains(path, "/messages/a%2Fb@example.com/thread/patches/grep") {
		t.Errorf("path = %q", path)
	}
	for _, want := range []string{"q=gone", "version=2", "ignore_case=true"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q missing %q", query, want)
		}
	}
	for _, want := range []string{"== version 2 ==", "-- v2-0001-foo.patch (attachment 9, patch 1", "a.c:5:-gone", "== version unversioned =="} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	for _, want := range []string{"scanned 10 patches", "skipped 3", "oldest scanned 2023-12-01"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q: %q", want, stderr)
		}
	}
}

func TestMessagesBuildsShowsFetchCommand(t *testing.T) {
	body := `{"data":[{"id":9,"patch_message_id":"abc@example.com","branch_name":"t42_3","topic_id":42,
	 "image_tag":"img:t42","hackorum_url":"h","github_branch_url":"x","api_url":"a",
	 "fetch_command":"git fetch https://github.com/hackorum-dev/postgres cf/1234"}]}`
	var out string
	captureStderr(t, func() {
		_, _, out = runStub(t, body, "messages", "builds", "abc@example.com", "--no-live")
	})
	if !strings.Contains(out, "FETCH") || !strings.Contains(out, "git fetch https://github.com/hackorum-dev/postgres cf/1234") {
		t.Errorf("output:\n%s", out)
	}
}

func TestAttachmentsGrepHunkHeaderMatchPrintsOnce(t *testing.T) {
	body := `{"data":{"attachment_id":1,"matches":[{"path":"a.c","hunk_header":"@@ -1 +1 @@ f","old_line":null,"new_line":null,"sign":null,"text":"@@ -1 +1 @@ f","before":[],"after":[]}]},"meta":{"match_count":1,"truncated":false}}`
	_, _, out := runStub(t, body, "attachments", "grep", "1", "f", "-C", "0")
	if n := strings.Count(out, "@@ -1 +1 @@ f"); n != 1 {
		t.Errorf("hunk header printed %d times:\n%s", n, out)
	}
}

const threadPatchesBody = `{"data":[
 {"attachment_id":136688,"filename":"v2-0001-foo.patch","size":12345,"message_id":"<m@x>","sent_at":"2026-05-06T21:46:49Z","series_version":2,"series_seq":1,"format":"format-patch","subject":"Foo","file_count":3,"additions":40,"deletions":12},
 {"attachment_id":5,"filename":"x.diff","size":1,"message_id":"<n@x>","sent_at":"2026-05-01T00:00:00Z","series_version":null,"series_seq":null,"format":"diff","subject":null,"file_count":1,"additions":1,"deletions":0}],
 "next_cursor":"CUR","prev_cursor":null,"total":2,"total_exact":true}`

func TestMessagesPatches(t *testing.T) {
	path, query, out := runStub(t, threadPatchesBody, "messages", "patches", "<a/b@example.com>",
		"--version", "2", "--limit", "10", "--after", "abc")
	if !strings.HasSuffix(path, "/messages/a%2Fb@example.com/thread/patches") {
		t.Errorf("path = %q", path)
	}
	for _, want := range []string{"version=2", "limit=10", "after=abc"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q missing %q", query, want)
		}
	}
	for _, want := range []string{"VER", "SEQ", "ATTACHMENT", "FILES", "+/-", "SENT", "FILENAME",
		"136688", "+40/-12", "v2-0001-foo.patch", "x.diff"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestMessagesPatchesDefaultsAndJSON(t *testing.T) {
	_, query, out := runStub(t, threadPatchesBody, "messages", "patches", "a@x", "--json")
	if query != "" || !strings.Contains(out, `"attachment_id"`) {
		t.Errorf("query = %q out = %s", query, out)
	}
}

func TestMessagesCommitsPath(t *testing.T) {
	path, _, _ := runStub(t, `{"data":[]}`, "messages", "commits", "abc@example.com")
	if !strings.HasSuffix(path, "/messages/abc@example.com/thread/commits") {
		t.Errorf("path = %q", path)
	}
}
