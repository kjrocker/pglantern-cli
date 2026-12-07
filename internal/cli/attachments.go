package cli

import (
	"fmt"
	"os"
	"strconv"

	"git.kehvyn.dev/kevin/pglantern-cli/internal/api"
	"git.kehvyn.dev/kevin/pglantern-cli/internal/output"
	"github.com/spf13/cobra"
)

func newAttachmentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "attachments",
		Short: "Browse message attachments",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			q := collectQuery(cmd, "sort", "dir", "limit", "after", "before")
			return getRenderPage(cmd, "/attachments", q, func(page api.Page[api.AttachmentRow]) {
				if len(page.Data) == 0 {
					output.EmptyNote("no results")
					return
				}
				rows := make([][]string, 0, len(page.Data))
				for _, a := range page.Data {
					rows = append(rows, []string{
						strconv.Itoa(a.ID), output.Truncate(a.Filename, 40), a.ContentType,
						output.HumanBytes(int64(a.Size)), patchCell(a.IsPatch),
						output.OrDash(a.MessageSentAt), output.OrDash(a.MessageID),
					})
				}
				output.Table(os.Stdout,
					[]string{"ID", "FILENAME", "TYPE", "SIZE", "PATCH", "SENT AT", "MESSAGE-ID"}, rows)
				output.CursorFooter(page.NextCursor)
			})
		},
	}
	addEnumFlag(cmd, "sort", "sort key (default newest first)", "date", "size")
	addEnumFlag(cmd, "dir", "sort direction", "asc", "desc")
	addPaginationFlags(cmd)

	cmd.AddCommand(newAttachmentsGetCmd(), newAttachmentsPatchCmd(), newAttachmentsRawCmd(), newAttachmentsGrepCmd())
	return cmd
}

func attachmentID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return 0, usagef("attachment id must be an integer, got %q", arg)
	}
	return id, nil
}

func newAttachmentsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show one attachment's metadata",
		Args:  requireArg("an attachment id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := attachmentID(args[0])
			if err != nil {
				return err
			}
			return getRender(cmd, fmt.Sprintf("/attachments/%d", id), nil,
				func(item api.Item[api.AttachmentRow]) {
					a := item.Data
					output.Detail(os.Stdout, [][2]string{
						{"Id", strconv.Itoa(a.ID)},
						{"Filename", a.Filename},
						{"Type", a.ContentType},
						{"Size", output.HumanBytes(int64(a.Size))},
						{"Patch", strconv.FormatBool(a.IsPatch)},
						{"Message-Id", output.OrDash(a.MessageID)},
						{"Sent", output.OrDash(a.MessageSentAt)},
					})
				})
		},
	}
}

func newAttachmentsPatchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "patch <id>",
		Short: "Show the parsed patch summary for a patch attachment",
		Args:  requireArg("an attachment id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := attachmentID(args[0])
			if err != nil {
				return err
			}
			return getRender(cmd, fmt.Sprintf("/attachments/%d/patch", id), nil,
				func(item api.Item[api.Patch]) {
					p := item.Data
					output.Detail(os.Stdout, [][2]string{
						{"Attachment", strconv.Itoa(id)},
						{"Format", p.Format},
						{"Series", seriesLabel(p.PatchSeries)},
						{"Subject", p.Subject},
					})
					if len(p.Files) > 0 {
						fmt.Println()
						rows := make([][]string, 0, len(p.Files))
						for _, f := range p.Files {
							rows = append(rows, []string{
								f.Path, fmt.Sprintf("+%d", f.Additions), fmt.Sprintf("-%d", f.Deletions),
							})
						}
						output.Table(os.Stdout, []string{"PATH", "ADD", "DEL"}, rows)
					}
				})
		},
	}
}

func newAttachmentsRawCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "raw <id>",
		Short: "Print a patch attachment's text, as posted",
		Long: "Print a patch attachment's text exactly as posted (gzipped parts arrive\n" +
			"decompressed), for piping into diff, interdiff or git apply. Only patch\n" +
			"attachments are served; any other attachment is a not-found error.\n\n" +
			"  lantern attachments raw 1234 > v7-0001.patch\n" +
			"  interdiff <(lantern attachments raw 1234) <(git show <sha>)\n" +
			"  lantern attachments raw 1234 --path src/backend/access/heap/heapam.c",
		Args: requireArg("an attachment id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := attachmentID(args[0])
			if err != nil {
				return err
			}
			q := collectQuery(cmd, "path")
			return getRaw(cmd, fmt.Sprintf("/attachments/%d/raw", id), q)
		},
	}
	cmd.Flags().String("path", "", "only this file's diff sections (exact tree path)")
	return cmd
}
