package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"git.kehvyn.dev/kevin/pglantern-cli/internal/api"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/config"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/hackorum"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/output"
	"github.com/spf13/cobra"
)

// normalizeMessageID strips the optional <> a mail header wraps a Message-Id
// in; the archive stores (and routes on) the bracket-stripped RFC id.
func normalizeMessageID(arg string) string {
	return strings.Trim(arg, "<>")
}

// messagePath builds a /messages path, percent-encoding the raw Message-Id into
// a single path segment (url.PathEscape turns "/" into "%2F"), which the API
// percent-decodes back to the raw id.
func messagePath(arg string, suffix string) string {
	return "/messages/" + url.PathEscape(normalizeMessageID(arg)) + suffix
}

// senderDisplay renders the "From" column as the sender's display name — the
// table deliberately carries no email address; --json and --full still do. Every
// summary-returning endpoint preloads the sender, so the display name is
// normally there; a sender with no display name degrades to the bare email, and
// from_raw is a defensive fallback for a summary with no sender at all.
func senderDisplay(m api.MessageSummary) string {
	if m.Sender != nil {
		if m.Sender.DisplayName != "" {
			return m.Sender.DisplayName
		}
		if m.Sender.Email != "" {
			return m.Sender.Email
		}
	}
	return m.FromRaw
}

func messageRows(msgs []api.MessageSummary) [][]string {
	rows := make([][]string, 0, len(msgs))
	for _, m := range msgs {
		rows = append(rows, []string{
			m.SentAt,
			output.Truncate(senderDisplay(m), 40),
			output.Truncate(m.Subject, 64),
			m.MessageID,
		})
	}
	return rows
}

func messageTable(msgs []api.MessageSummary) {
	output.Table(os.Stdout, []string{"SENT AT", "FROM", "SUBJECT", "MESSAGE-ID"}, messageRows(msgs))
}

// messageDetail renders one full message: headers, attachment table, body. Used
// by `messages get` and by --full on the collection commands, so a full row
// reads identically however you fetched it — mirroring the server's guarantee
// that both come from the same shape.
func messageDetail(m api.MessageFull) {
	pairs := [][2]string{
		{"Message-Id", m.MessageID},
		{"Subject", m.Subject},
		{"From", m.FromRaw},
		{"To", m.ToRaw},
	}
	if m.CcRaw != "" {
		pairs = append(pairs, [2]string{"Cc", m.CcRaw})
	}
	pairs = append(pairs,
		[2]string{"Sent at", m.SentAt},
		[2]string{"Thread", m.ThreadID},
		[2]string{"Archive", m.ArchiveURL},
		[2]string{"Link", m.HTMLURL},
	)
	output.Detail(os.Stdout, pairs)
	if len(m.Attachments) > 0 {
		fmt.Println()
		rows := make([][]string, 0, len(m.Attachments))
		for _, a := range m.Attachments {
			rows = append(rows, []string{fmt.Sprint(a.ID), a.Filename, a.ContentType, attachmentPatchCell(a)})
		}
		output.Table(os.Stdout, []string{"ATTACHMENT", "FILENAME", "TYPE", "PATCH"}, rows)
	}
	fmt.Println()
	fmt.Println(m.BodyText)
}

// renderMessagePage fetches a message collection and renders it: the summary
// table by default, or a `messages get`-style block per row under --full. The
// branch is here rather than in the render callback because the two modes
// decode into different types.
func renderMessagePage(cmd *cobra.Command, path string, q url.Values, footer bool) error {
	if full, _ := cmd.Flags().GetBool("full"); full {
		q.Set("response", "full")
		return getRenderPage(cmd, path, q, func(page api.Page[api.MessageFull]) {
			if len(page.Data) == 0 {
				output.EmptyNote("no results")
				return
			}
			for i, m := range page.Data {
				if i > 0 {
					fmt.Println()
				}
				messageDetail(m)
			}
			if footer {
				output.CursorFooter(page.NextCursor)
			}
		})
	}
	return getRenderPage(cmd, path, q, func(page api.Page[api.MessageSummary]) {
		if len(page.Data) == 0 {
			output.EmptyNote("no results")
			return
		}
		messageTable(page.Data)
		if footer {
			output.CursorFooter(page.NextCursor)
		}
	})
}

// addFullFlag registers --full on a message collection command. It maps to the
// server's `response=full`, not a `full=` param, so it can't ride collectQuery.
func addFullFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("full", false,
		"return full message rows (body_text, attachments) instead of summaries")
}

// patchCell renders the is-patch marker: yes/-, matching lists' ACTIVE column.
func patchCell(isPatch bool) string {
	if isPatch {
		return "yes"
	}
	return "-"
}

// attachmentPatchCell is the PATCH column for a full message's attachment:
// the series position when the server parsed one, "yes" for a patch with no
// series tag, "-" for anything else.
func attachmentPatchCell(a api.AttachmentRef) string {
	if a.Patch == nil {
		return patchCell(a.IsPatch)
	}
	if label := seriesLabel(*a.Patch); label != "-" {
		return label
	}
	return "yes"
}

// seriesLabel renders a patch's series position — "v3 patch 2", "v3", or "-"
// when the filename and subject carried no version tag.
func seriesLabel(p api.PatchSeries) string {
	if p.SeriesVersion == nil {
		return "-"
	}
	label := fmt.Sprintf("v%d", *p.SeriesVersion)
	if p.SeriesSeq != nil {
		label = fmt.Sprintf("%s patch %d", label, *p.SeriesSeq)
	}
	return label
}

// commitHeader names the columns in the order commitRows emits them. Every
// commit table must use the pair together so header and rows can't drift.
var commitHeader = commitHeaderFor("COMMITTED AT")

// authoredCommitHeader pairs with authoredCommitRows: `commits --sort authored`
// shows the date it ordered by, not the one it didn't.
var authoredCommitHeader = commitHeaderFor("AUTHORED AT")

func commitHeaderFor(date string) []string {
	return []string{"SHA", "AUTHOR", date, "SUBJECT"}
}

func commitRows(commits []api.CommitSummary) [][]string {
	return commitRowsOn(commits, func(c api.CommitSummary) string { return c.CommittedAt })
}

func authoredCommitRows(commits []api.CommitSummary) [][]string {
	return commitRowsOn(commits, func(c api.CommitSummary) string { return c.AuthoredAt })
}

func commitRowsOn(commits []api.CommitSummary, date func(api.CommitSummary) string) [][]string {
	rows := make([][]string, 0, len(commits))
	for _, c := range commits {
		rows = append(rows, []string{
			c.SHA,
			output.Truncate(fmt.Sprintf("%s <%s>", c.AuthorName, c.AuthorEmail), 40),
			date(c),
			output.Truncate(c.Subject, 64),
		})
	}
	return rows
}

func newMessagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "messages",
		Short: "Browse archived messages",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rejectPaginationWithIDs(cmd); err != nil {
				return err
			}
			q := collectQuery(cmd, "list", "from", "to", "dir", "limit", "after", "before")
			collectArrayQuery(cmd, q, "sender-id")
			ids, err := collectIDs(cmd, cmd.InOrStdin())
			if err != nil {
				return err
			}
			for _, id := range ids {
				q.Add("ids[]", normalizeMessageID(id))
			}
			return renderMessagePage(cmd, "/messages", q, true)
		},
	}
	cmd.Flags().String("list", "", "restrict to one mailing list by name")
	cmd.Flags().String("from", "", "ISO-8601 lower bound on sent_at")
	cmd.Flags().String("to", "", "ISO-8601 upper bound on sent_at")
	cmd.Flags().StringArray("sender-id", nil, "only messages from this sender id (repeatable; any-of)")
	addEnumFlag(cmd, "dir", "sort direction", "asc", "desc")
	addPaginationFlags(cmd)
	addIDFlag(cmd, "fetch exactly this Message-Id")
	addFullFlag(cmd)

	cmd.AddCommand(
		newMessagesGetCmd(),
		newMessagesOpenCmd(),
		newMessagesThreadCmd(),
		newMessagesCommitsCmd(),
		newMessagesCommitfestCmd(),
		newMessagesBuildsCmd(),
		newMessagesPatchGrepCmd(),
		newMessagesPatchesCmd(),
		newMessagesRefsCmd(),
	)
	return cmd
}

func newMessagesOpenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "open <message-id>",
		Short: "Open a message's upstream archive page (--site for the pgLantern page)",
		Args:  requireArg("a message id"),
		// Always client-side — a Message-Id builds a URL with no round-trip.
		RunE: func(cmd *cobra.Command, args []string) error {
			id := normalizeMessageID(args[0])
			host := hostFor(cmd)
			return openURL(cmd, messageArchiveURL(id), messageSiteURL(host, id))
		},
	}
	addOpenFlags(cmd)
	return cmd
}

func newMessagesGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <message-id>",
		Short: "Show one message by Message-Id",
		Args:  requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "")
			return getRender(cmd, path, nil, func(item api.Item[api.MessageFull]) {
				messageDetail(item.Data)
			})
		},
	}
}

func newMessagesThreadCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thread <message-id>",
		Short: "Show the whole thread containing a message",
		Args:  requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "/thread")
			return renderMessagePage(cmd, path, url.Values{}, false)
		},
	}
	addFullFlag(cmd)
	return cmd
}

func newMessagesCommitsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commits <message-id>",
		Short: "Show commits that landed from a message's thread",
		Args:  requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "/thread/commits")
			return getRender(cmd, path, nil, func(page api.Page[api.CommitGroup]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no commits landed from this thread")
					return
				}
				for i, group := range page.Data {
					if i > 0 {
						fmt.Println()
					}
					fmt.Printf("# %s\n", group.Subject)
					output.Table(os.Stdout, commitHeader, commitRows(group.Commits))
				}
			})
		},
	}
}

func newMessagesRefsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refs <message-id>",
		Short: "Show references extracted from a message (shas, paths, CVEs, …)",
		Args:  requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "/refs")
			return getRender(cmd, path, nil, func(page api.Page[api.Ref]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no results")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, r := range page.Data {
					rows = append(rows, []string{r.RefType, r.Value, output.OrDash(r.ResolvedSHA)})
				}
				output.Table(os.Stdout, []string{"TYPE", "VALUE", "RESOLVED SHA"}, rows)
			})
		},
	}
}

func newMessagesCommitfestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commitfest <message-id>",
		Short: "Show the commitfest patches attached to a message's thread",
		Args:  requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "/thread/commitfest")
			return getRender(cmd, path, nil, func(page api.Page[api.CfPatchSummary]) {
				if len(page.Data) == 0 {
					output.EmptyNote("this thread never entered a commitfest")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, p := range page.Data {
					rows = append(rows, []string{
						strconv.Itoa(p.ID), cfEntryStatus(p.Current), cfEntryName(p.Current),
						output.Truncate(p.Name, 64),
					})
				}
				output.Table(os.Stdout, []string{"PATCH", "STATUS", "CF", "NAME"}, rows)
			})
		},
	}
}

func newMessagesBuildsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "builds <message-id>",
		Short: "Show the hackorum CI builds of a message's thread, newest first",
		Long: `Show the hackorum branch of every patch message in a message's thread, newest
first, with live CI status fetched from hackorum.dev: apply result, CI verdict,
test counts and the image pinned to exactly that patchset (falling back to the
thread's moving tag). Failed test names are listed under failing builds.

pgLantern stores only the linkage; the live status comes straight from
hackorum.dev's public API, one request per hackorum topic. Set HACKORUM_TOKEN
(or "hackorum_token" in the config file) to send your own hackorum token. If
hackorum.dev is unreachable the linkage is printed with a note on stderr.
--no-live skips hackorum.dev entirely. --json adds a "hackorum" key to each row
holding hackorum's branch object, or null.`,
		Args: requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := messagePath(args[0], "/thread/builds")
			body, err := getBody(cmd, path, nil)
			if err != nil {
				return err
			}
			jsonMode, _ := cmd.Flags().GetBool("json")
			noLive, _ := cmd.Flags().GetBool("no-live")
			if jsonMode && noLive {
				return output.JSON(os.Stdout, body)
			}
			var resp api.MessageBuildsResponse
			if err := json.Unmarshal(body, &resp); err != nil {
				return fmt.Errorf("decoding response: %w", err)
			}
			if len(resp.Data) == 0 && !jsonMode {
				output.EmptyNote("no hackorum builds for this thread")
				return nil
			}

			var live map[int]hackorum.Branch
			if !noLive && len(resp.Data) > 0 {
				live, err = fetchLiveBuilds(resp.Data)
				if err != nil {
					fmt.Fprintf(os.Stderr, "# hackorum.dev live status unavailable (%v); showing linkage only\n", err)
				}
			}
			if jsonMode {
				return buildsJSON(body, live)
			}
			if live == nil {
				renderBuildLinkage(resp.Data)
			} else {
				renderLiveBuilds(resp.Data, live)
			}
			for _, u := range buildTopicURLs(resp.Data) {
				fmt.Fprintf(os.Stderr, "# CI page: %s\n", u)
			}
			return nil
		},
	}
	cmd.Flags().Bool("no-live", false, "print pgLantern's linkage only; don't call hackorum.dev")
	return cmd
}

// hackorumBaseURL is a variable so tests can point it at a stub server.
var hackorumBaseURL = hackorum.DefaultBaseURL

// hackorumToken resolves the user's own hackorum token: $HACKORUM_TOKEN, then
// the config file. Empty means anonymous.
func hackorumToken() string {
	if t := os.Getenv("HACKORUM_TOKEN"); t != "" {
		return t
	}
	cfg, _ := config.Load()
	return cfg.HackorumToken
}

// fetchLiveBuilds lists each distinct hackorum topic once, sequentially, and
// returns its branches keyed by branch id.
func fetchLiveBuilds(builds []api.Build) (map[int]hackorum.Branch, error) {
	hc := hackorum.New(hackorumBaseURL, hackorumToken(), "lantern/"+version)
	live := map[int]hackorum.Branch{}
	seen := map[int]bool{}
	for _, b := range builds {
		if seen[b.TopicID] {
			continue
		}
		seen[b.TopicID] = true
		branches, err := hc.TopicBranches(b.TopicID)
		if err != nil {
			return nil, err
		}
		for id, br := range branches {
			live[id] = br
		}
	}
	return live, nil
}

// buildsJSON re-emits pgLantern's rows, each with a "hackorum" key holding
// hackorum's branch object as sent, or null (no live data, or not found).
func buildsJSON(body []byte, live map[int]hackorum.Branch) error {
	var resp struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	for _, row := range resp.Data {
		var id int
		_ = json.Unmarshal(row["id"], &id)
		row["hackorum"] = json.RawMessage("null")
		if br, ok := live[id]; ok {
			row["hackorum"] = br.Raw
		}
	}
	if resp.Data == nil {
		resp.Data = []map[string]json.RawMessage{}
	}
	out, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return output.JSON(os.Stdout, out)
}

func renderBuildLinkage(builds []api.Build) {
	rows := make([][]string, 0, len(builds))
	for _, b := range builds {
		rows = append(rows, []string{
			output.Truncate(b.BranchName, 48), output.Truncate(b.PatchMessageID, 60), b.ImageTag,
			dashIfEmpty(b.FetchCommand),
		})
	}
	output.Table(os.Stdout, []string{"BRANCH", "PATCH MESSAGE", "IMAGE TAG", "FETCH"}, rows)
}

func renderLiveBuilds(builds []api.Build, live map[int]hackorum.Branch) {
	rows := make([][]string, 0, len(builds))
	for _, b := range builds {
		br, ok := live[b.ID]
		if !ok {
			rows = append(rows, []string{output.Truncate(b.BranchName, 48), "-", "-", "-", b.ImageTag, dashIfEmpty(b.FetchCommand)})
			continue
		}
		rows = append(rows, []string{
			output.Truncate(b.BranchName, 48), buildApply(br), output.OrDash(br.CIStatus),
			buildTests(br), buildImage(b, br), dashIfEmpty(b.FetchCommand),
		})
	}
	output.Table(os.Stdout, []string{"BRANCH", "APPLY", "CI", "TESTS", "IMAGE", "FETCH"}, rows)
	for _, b := range builds {
		br, ok := live[b.ID]
		if !ok || br.LatestRun == nil || len(br.LatestRun.FailedTests) == 0 {
			continue
		}
		fmt.Fprintf(os.Stdout, "\n%s failed:\n", b.BranchName)
		for _, t := range br.LatestRun.FailedTests {
			fmt.Fprintf(os.Stdout, "  - %s\n", t)
		}
	}
}

// buildApply renders the apply result, with the failure stage when it failed
// and a superseded marker.
func buildApply(br hackorum.Branch) string {
	s := br.Status
	if s == "" {
		s = "-"
	}
	if br.FailureStage != nil && *br.FailureStage != "" {
		s += " (" + *br.FailureStage + ")"
	}
	if br.Superseded {
		s += ", superseded"
	}
	return s
}

// buildTests renders "total" or "total (n failed)"; "-" when no run reported.
func buildTests(br hackorum.Branch) string {
	r := br.LatestRun
	if r == nil || r.TestsTotal == nil {
		return "-"
	}
	if n := len(r.FailedTests); n > 0 {
		return fmt.Sprintf("%d (%d failed)", *r.TestsTotal, n)
	}
	return strconv.Itoa(*r.TestsTotal)
}

// buildImage is the digest pinned to exactly this patchset, else the thread's
// moving tag.
func buildImage(b api.Build, br hackorum.Branch) string {
	if r := br.LatestRun; r != nil && r.ImagePullRef != nil && *r.ImagePullRef != "" {
		return *r.ImagePullRef
	}
	return b.ImageTag
}

// buildTopicURLs is each distinct hackorum CI page, in row order.
func buildTopicURLs(builds []api.Build) []string {
	var urls []string
	seen := map[string]bool{}
	for _, b := range builds {
		if !seen[b.HackorumURL] {
			seen[b.HackorumURL] = true
			urls = append(urls, b.HackorumURL)
		}
	}
	return urls
}

func newMessagesPatchesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "patches <message-id>",
		Short: "List every patch posted to a message's thread, newest mail first",
		Long: "List the patch attachments posted across a message's thread, newest mail\n" +
			"first (parts within a mail in posting order), with series version/position,\n" +
			"file count and added/deleted lines. Use it to see a thread's series before\n" +
			"`messages patch-grep --version`. --version limits it to one series version.\n\n" +
			"  lantern messages patches '<id@example.com>' --version 3",
		Args: requireArg("a message id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := collectQuery(cmd, "version", "limit", "after", "before")
			return getRenderPage(cmd, messagePath(args[0], "/thread/patches"), q, func(page api.Page[api.ThreadPatchRow]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no patches in this thread")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, p := range page.Data {
					rows = append(rows, []string{
						intCell(p.SeriesVer), intCell(p.SeriesSeq), strconv.Itoa(p.AttachmentID),
						strconv.Itoa(p.FileCount), fmt.Sprintf("+%d/-%d", p.Additions, p.Deletions),
						p.SentAt, output.Truncate(p.Filename, 60),
					})
				}
				output.Table(os.Stdout,
					[]string{"VER", "SEQ", "ATTACHMENT", "FILES", "+/-", "SENT", "FILENAME"}, rows)
				output.CursorFooter(page.NextCursor)
			})
		},
	}
	cmd.Flags().Int("version", 0, "only this series version")
	addPaginationFlags(cmd)
	return cmd
}

func intCell(n *int) string {
	if n == nil {
		return "-"
	}
	return strconv.Itoa(*n)
}
