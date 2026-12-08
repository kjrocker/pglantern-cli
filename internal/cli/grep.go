package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"git.kehvyn.dev/kevin/pglantern-cli/internal/api"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/output"
	"github.com/spf13/cobra"
)

// addGrepFlags registers the flags the two grep endpoints share.
func addGrepFlags(cmd *cobra.Command) {
	cmd.Flags().BoolP("ignore-case", "i", false, "case-insensitive match")
	cmd.Flags().String("path", "", "only files whose path starts with this prefix")
	cmd.Flags().IntP("context", "C", 2, "context lines around each match (0-5)")
	cmd.Flags().Int("limit", 100, "maximum matches (1-500)")
}

func newAttachmentsGrepCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grep <id> <pattern>",
		Short: "Regex-search one patch attachment, grep-style",
		Long: "Search a patch attachment's lines with a regular expression (max 256\n" +
			"characters). Output is path:line:diff-line with context lines; --json\n" +
			"prints the API response.\n\n" +
			"  lantern attachments grep 1234 'heap_insert\\('\n" +
			"  lantern attachments grep 1234 -i todo --path src/backend/ -C 0",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := attachmentID(args[0])
			if err != nil {
				return err
			}
			q := collectQuery(cmd, "ignore-case", "path", "context", "limit")
			q.Set("q", args[1])
			body, err := getBody(cmd, fmt.Sprintf("/attachments/%d/grep", id), q)
			if err != nil {
				return err
			}
			if jsonMode, _ := cmd.Flags().GetBool("json"); jsonMode {
				return output.JSON(os.Stdout, body)
			}
			var resp api.AttachmentGrepResponse
			if err := json.Unmarshal(body, &resp); err != nil {
				return fmt.Errorf("decoding response: %w", err)
			}
			if len(resp.Data.Matches) == 0 {
				output.EmptyNote("no matches")
				return nil
			}
			renderGrepMatches(os.Stdout, resp.Data.Matches)
			if resp.Meta.Truncated {
				fmt.Fprintf(os.Stderr, "# truncated at %d matches; raise --limit or narrow --path\n", resp.Meta.MatchCount)
			}
			return nil
		},
	}
	addGrepFlags(cmd)
	return cmd
}

func newMessagesPatchGrepCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "patch-grep <message-id> <pattern>",
		Short: "Regex-search every patch in a message's thread, newest version first",
		Long: "Search the patches attached across a message's thread with a regular\n" +
			"expression (max 256 characters), grouped by series version and patch,\n" +
			"newest version first. --version limits it to one series version. A scan\n" +
			"summary (scanned/skipped patches, truncation) goes to stderr.\n\n" +
			"  lantern messages patch-grep '<id@example.com>' 'GUC_NOT_IN_SAMPLE' --version 3",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := collectQuery(cmd, "ignore-case", "path", "context", "limit", "version")
			q.Set("q", args[1])
			body, err := getBody(cmd, messagePath(args[0], "/thread/patches/grep"), q)
			if err != nil {
				return err
			}
			if jsonMode, _ := cmd.Flags().GetBool("json"); jsonMode {
				return output.JSON(os.Stdout, body)
			}
			var resp api.PatchGrepResponse
			if err := json.Unmarshal(body, &resp); err != nil {
				return fmt.Errorf("decoding response: %w", err)
			}
			total := 0
			for _, v := range resp.Data {
				for _, p := range v.Patches {
					total += len(p.Matches)
				}
			}
			if total == 0 {
				output.EmptyNote("no matches")
			}
			first := true
			for _, v := range resp.Data {
				if !first {
					fmt.Println()
				}
				first = false
				fmt.Printf("== version %s ==\n", versionLabel(v.SeriesVersion))
				for _, p := range v.Patches {
					seq := "-"
					if p.SeriesSeq != nil {
						seq = fmt.Sprint(*p.SeriesSeq)
					}
					fmt.Printf("-- %s (attachment %d, patch %s, %s, %s)\n",
						p.Filename, p.AttachmentID, seq, dashIfEmpty(p.SentAt), p.MessageID)
					renderGrepMatches(os.Stdout, p.Matches)
				}
			}
			m := resp.Meta
			note := fmt.Sprintf("# scanned %d patches (%s), skipped %d", m.ScannedPatches,
				output.HumanBytes(m.ScannedBytes), m.SkippedPatches)
			if m.OldestScannedSentAt != "" {
				note += ", oldest scanned " + m.OldestScannedSentAt
			}
			if m.Truncated {
				note += "; truncated (raise --limit or narrow --path/--version)"
			}
			fmt.Fprintln(os.Stderr, note)
			return nil
		},
	}
	addGrepFlags(cmd)
	cmd.Flags().Int("version", 0, "only this series version")
	return cmd
}

func versionLabel(v *int) string {
	if v == nil {
		return "unversioned"
	}
	return fmt.Sprint(*v)
}

// renderGrepMatches prints matches grep-style: `path:line:text`, with context
// lines as `path-text` and a `--` between matches. Text is the raw diff line,
// so it already starts with its +/-/space sign. A hunk header is
// printed once each time it changes. Lines outside any file (commit message,
// patch header) have no path or line and print as `(header):text`.
func renderGrepMatches(w *os.File, matches []api.GrepMatch) {
	lastHunk := ""
	for i, m := range matches {
		path := "(header)"
		if m.Path != nil {
			path = *m.Path
		}
		if i > 0 && (len(m.Before) > 0 || len(m.After) > 0 || len(matches[i-1].After) > 0) {
			fmt.Fprintln(w, "--")
		}
		if m.HunkHeader != nil && *m.HunkHeader != lastHunk {
			lastHunk = *m.HunkHeader
			// A match on the hunk header line itself prints once, as the match.
			if m.Text != lastHunk {
				fmt.Fprintf(w, "%s:%s\n", path, lastHunk)
			}
		}
		for _, l := range m.Before {
			fmt.Fprintf(w, "%s-%s\n", path, l)
		}
		loc := ""
		switch {
		case m.NewLine != nil:
			loc = fmt.Sprint(*m.NewLine)
		case m.OldLine != nil:
			loc = fmt.Sprint(*m.OldLine)
		}
		fmt.Fprintf(w, "%s:%s:%s\n", path, loc, m.Text)
		for _, l := range m.After {
			fmt.Fprintf(w, "%s-%s\n", path, l)
		}
	}
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
