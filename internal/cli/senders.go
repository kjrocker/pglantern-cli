package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"git.kehvyn.dev/kevin/pglantern-cli/internal/api"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/output"
	"github.com/spf13/cobra"
)

func senderStatCells(s *api.SenderStats) (count, first, last string) {
	if s == nil {
		return "-", "-", "-"
	}
	return strconv.Itoa(s.MessageCount), output.OrDash(s.FirstMessageAt), output.OrDash(s.LastMessageAt)
}

// senderStatIDs renders the boundary Message-Id handles for the detail view.
func senderStatIDs(s *api.SenderStats) (firstID, lastID string) {
	if s == nil {
		return "-", "-"
	}
	return output.OrDash(s.FirstMessageID), output.OrDash(s.LastMessageID)
}

func newSendersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "senders [query...]",
		Short: "Browse people who have posted to the lists",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rejectPaginationWithIDs(cmd); err != nil {
				return err
			}
			q := collectQuery(cmd, "q", "list", "first-from", "first-to", "last-from", "last-to",
				"sort", "dir", "limit", "after", "before")
			if err := positionalQuery(cmd, args, q); err != nil {
				return err
			}
			ids, err := collectIDs(cmd, cmd.InOrStdin())
			if err != nil {
				return err
			}
			// Passed through unchecked: the server drops non-integers silently,
			// and erroring here would break subset semantics on a piped list.
			for _, id := range ids {
				q.Add("ids[]", id)
			}
			return getRenderPage(cmd, "/senders", q, func(page api.Page[api.SenderSummary]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no results")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, s := range page.Data {
					count, first, last := senderStatCells(s.Stats)
					rows = append(rows, []string{
						strconv.Itoa(s.ID), output.Truncate(s.DisplayName, 40),
						s.Email, count, first, last,
					})
				}
				output.Table(os.Stdout,
					[]string{"ID", "NAME", "EMAIL", "MESSAGES", "FIRST", "LAST"}, rows)
				output.CursorFooter(page.NextCursor)
			})
		},
	}
	cmd.Flags().String("q", "", "substring match on email or display name")
	cmd.Flags().String("list", "", "restrict to senders who posted to this mailing list (stats scope to it too)")
	cmd.Flags().String("first-from", "", "only senders whose first post is on/after this date (ISO-8601; per-list with --list)")
	cmd.Flags().String("first-to", "", "only senders whose first post is on/before this date (ISO-8601; per-list with --list)")
	cmd.Flags().String("last-from", "", "only senders whose last post is on/after this date (ISO-8601; per-list with --list)")
	cmd.Flags().String("last-to", "", "only senders whose last post is on/before this date (ISO-8601; per-list with --list)")
	addEnumFlag(cmd, "sort", "sort key", "messages", "first", "last")
	addEnumFlag(cmd, "dir", "sort direction", "asc", "desc")
	addPaginationFlags(cmd)
	addIDFlag(cmd, "fetch exactly this sender id")

	cmd.AddCommand(newSendersGetCmd(), newSendersRoleCmd())
	return cmd
}

func newSendersRoleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "role <role>",
		Short: "List every sender holding a contributor role",
		Long: "List every sender holding a contributor role: committer, past_committer,\n" +
			"core_team, major_contributor, significant_contributor, past_major_contributor,\n" +
			"past_significant_contributor, or contributor (core team, major or significant).\n" +
			"Senders are addresses, so one person can be several rows.",
		Example: "  lantern senders role committer --json | jq '.data[].id'",
		Args:    requireArg("a role, e.g. committer"),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := collectQuery(cmd, "limit", "after", "before")
			// Unchecked: the server owns the role list, and its 422 names them all.
			q.Set("role", args[0])
			return getRenderPage(cmd, "/senders/role", q, func(page api.Page[api.Sender]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no results")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, s := range page.Data {
					rows = append(rows, []string{
						strconv.Itoa(s.ID), output.Truncate(s.DisplayName, 40), s.Email,
					})
				}
				output.Table(os.Stdout, []string{"ID", "NAME", "EMAIL"}, rows)
				output.CursorFooter(page.NextCursor)
			})
		},
	}
	addPaginationFlags(cmd)
	cmd.Flags().Lookup("limit").Usage = "page size (server default and max 1000)"
	return cmd
}

func newSendersGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show one sender and their recent messages",
		Args:  requireArg("a sender id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return usagef("sender id must be an integer, got %q", args[0])
			}
			return getRender(cmd, fmt.Sprintf("/senders/%d", id), nil,
				func(item api.Item[api.SenderFull]) {
					s := item.Data
					count, first, last := senderStatCells(s.Stats)
					firstID, lastID := senderStatIDs(s.Stats)
					output.Detail(os.Stdout, [][2]string{
						{"Id", strconv.Itoa(s.ID)},
						{"Name", s.DisplayName},
						{"Email", s.Email},
						{"Messages", count},
						{"First", first},
						{"First message", firstID},
						{"Last", last},
						{"Last message", lastID},
						{"Identity ids", identityIDsCell(s.Identity)},
						{"Roles", rolesCell(s.Roles)},
					})
					if len(s.Messages) > 0 {
						fmt.Println()
						rows := make([][]string, 0, len(s.Messages))
						for _, m := range s.Messages {
							rows = append(rows, []string{
								m.SentAt, output.Truncate(m.Subject, 64), m.MessageID,
							})
						}
						output.Table(os.Stdout, []string{"SENT AT", "SUBJECT", "MESSAGE-ID"}, rows)
					}
				})
		},
	}
}

// identityIDsCell lists the sender ids that share this sender's identity, the
// set to hand to --sender-id / --participant-id for the whole person.
func identityIDsCell(i *api.SenderIdentity) string {
	if i == nil || len(i.SenderIDs) == 0 {
		return "-"
	}
	ids := make([]string, len(i.SenderIDs))
	for n, id := range i.SenderIDs {
		ids[n] = strconv.Itoa(id)
	}
	return strings.Join(ids, ", ")
}

// rolesCell lists the roles the sender holds (e.g. committer), "-" for none.
func rolesCell(roles []string) string {
	if len(roles) == 0 {
		return "-"
	}
	return strings.Join(roles, ", ")
}
