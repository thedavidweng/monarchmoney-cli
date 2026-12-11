package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var transactionsAttachmentsCmd = &cobra.Command{
	Use:   "attachments",
	Short: "Manage transaction attachments",
	Long:  `The positional <transaction-id> selects the transaction; the --id flag on show, download, and delete selects the attachment within it. Find attachment IDs with attachments list. Receipt-inbox images are separate: see receipts download.`,
	Example: `  monarch transactions attachments list <transaction-id> --json
  monarch transactions attachments download <transaction-id> --id <attachment-id>`,
}

var transactionsAttachmentsShowCmd = &cobra.Command{
	Use:   "show <transaction-id>",
	Short: "Show an attachment for a transaction",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "transactions.attachments.show", "failed to get attachment",
			func(ctx context.Context, svc *monarch.Service) (*monarch.Attachment, error) {
				if attachmentID == "" {
					return nil, errors.New(errors.InvalidArguments, "--id flag is required", errors.CatValidation, false, nil)
				}
				return svc.GetTransactionAttachment(ctx, attachmentID)
			},
			func(a *monarch.Attachment) {
				fmt.Printf("ID:       %s\n", a.ID)
				fmt.Printf("Filename: %s\n", a.Filename)
				fmt.Printf("Size:     %d bytes\n", a.SizeBytes)
				fmt.Printf("URL:      %s\n", a.URL)
			})
	},
}

var transactionsAttachmentsDeleteCmd = &cobra.Command{
	Use:   "delete <transaction-id>",
	Short: "Delete an attachment from a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		txID := args[0]
		runMutation(cmd, "transactions.attachments.delete", "failed to delete attachment", safety.TierDestructive, func() (mutation, *errors.Error) {
			if attachmentID == "" {
				return mutation{}, errors.New(errors.InvalidArguments, "--id flag is required", errors.CatValidation, false, nil)
			}
			return mutation{
				resourceID: txID,
				planAfter:  map[string]string{"attachment_id": attachmentID},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.DeleteTransactionAttachment(ctx, attachmentID); err != nil {
						return nil, err
					}
					return map[string]string{"status": "deleted"}, nil
				},
				human: func() { fmt.Printf("Successfully deleted attachment %s.\n", attachmentID) },
			}, nil
		})
	},
}

var transactionsAttachmentsListCmd = &cobra.Command{
	Use:   "list <transaction-id>",
	Short: "List attachments for a transaction",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "transactions.attachments.list", "failed to list attachments",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.Attachment, error) {
				return svc.ListTransactionAttachments(ctx, args[0])
			},
			func(attachments []monarch.Attachment) {
				if len(attachments) == 0 {
					fmt.Println("No attachments found.")
					return
				}
				fmt.Printf("%-36s %-20s %s\n", "ID", "FILENAME", "SIZE")
				for _, a := range attachments {
					fmt.Printf("%-36s %-20s %d bytes\n", a.ID, a.Filename, a.SizeBytes)
				}
			})
	},
}

var transactionsAttachmentsDownloadCmd = &cobra.Command{
	Use:   "download <transaction-id>",
	Short: "Download an attachment for a transaction",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var outPath string
		run(cmd.Context(), "transactions.attachments.download", "failed to download attachment",
			func(ctx context.Context, svc *monarch.Service) (map[string]string, error) {
				if attachmentID == "" {
					return nil, errors.New(errors.InvalidArguments, "--id flag is required", errors.CatValidation, false, nil)
				}
				attachments, err := svc.ListTransactionAttachments(ctx, args[0])
				if err != nil {
					return nil, wrapError(err, "failed to list attachments")
				}
				var targetURL, targetFilename string
				for _, a := range attachments {
					if a.ID == attachmentID {
						targetURL = a.URL
						targetFilename = a.Filename
						break
					}
				}
				if targetURL == "" {
					return nil, errors.New(errors.ResourceNotFound, "attachment not found", errors.CatAPI, false, nil)
				}
				outPath = outputFile
				if outPath == "" {
					outPath = targetFilename
				}
				f, err := os.Create(outPath)
				if err != nil {
					return nil, errors.New(errors.InternalError, "failed to create output file: "+err.Error(), errors.CatInternal, false, err)
				}
				defer func() {
					if cerr := f.Close(); cerr != nil {
						fmt.Fprintf(os.Stderr, "warning: failed to close file: %v\n", cerr)
					}
				}()
				if err := svc.DownloadAttachment(ctx, targetURL, f); err != nil {
					return nil, wrapError(err, "failed to download attachment")
				}
				return map[string]string{"status": "downloaded", "path": outPath}, nil
			},
			func(_ map[string]string) {
				fmt.Printf("Downloaded attachment to %s\n", outPath)
			})
	},
}

var transactionsAttachmentsUploadCmd = &cobra.Command{
	Use:   "upload <transaction-id> <file>",
	Short: "Upload an attachment for a transaction (requires --confirm)",
	Long:  "Upload an image or PDF to a transaction using a signed upload from Monarch.",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		txID, path := args[0], args[1]
		runMutation(cmd, "transactions.attachments.upload", "failed to upload attachment", safety.TierMutation, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: txID,
				planAfter:  map[string]string{"file": path},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.UploadAttachment(ctx, txID, path); err != nil {
						return nil, err
					}
					return map[string]string{"status": "uploaded", "file": path}, nil
				},
				human: func() { fmt.Printf("Successfully uploaded %s to transaction %s.\n", path, txID) },
			}, nil
		})
	},
}

func configureTransactionAttachmentFlags() {
	transactionsAttachmentsDownloadCmd.Flags().StringVar(&attachmentID, "id", "", "attachment ID")
	transactionsAttachmentsDownloadCmd.Flags().StringVar(&outputFile, "output", "", "output file path")

	transactionsAttachmentsShowCmd.Flags().StringVar(&attachmentID, "id", "", "attachment ID")
	transactionsAttachmentsShowCmd.MarkFlagRequired("id") //nolint:errcheck // flag registered above

	transactionsAttachmentsDeleteCmd.Flags().StringVar(&attachmentID, "id", "", "attachment ID")
	transactionsAttachmentsDeleteCmd.MarkFlagRequired("id") //nolint:errcheck // flag registered above
}
