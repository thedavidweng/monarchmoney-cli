package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var (
	limit             int
	offset            int
	format            string
	outputFile        string
	exportCompression string
	txNotes           string
	txCategoryID      string
	attachmentID      string
	txStartDate       string
	txEndDate         string
	txAmount          float64
	txMerchant        string
	txDate            string
	txAccountID       string
	splitFile         string
	tagIDs            []string

	filterCategoryIDs []string
	filterAccountIDs  []string
	filterTagIDs      []string
	filterNeedsReview bool
	filterHasNotes    bool
	filterIsSplit     bool
	filterIsRecurring bool
	filterPending     bool
	filterHideReports bool
	filterGoalIDs     []string

	txHideFromReports bool
	txNeedsReview     bool
	txMarkReviewed    bool

	bulkTxIDs        []string
	bulkCategoryID   string
	bulkMarkReviewed bool
)

var transactionsCmd = &cobra.Command{
	Use:     "transactions",
	Short:   "Manage Monarch Money transactions",
	GroupID: "core",
	Example: "  monarch transactions list --limit 10 --json\n  monarch transactions search \"Amazon\"\n  monarch transactions update <id> --category cat_food --dry-run",
}

var transactionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List transactions",
	Run: func(cmd *cobra.Command, args []string) {
		var txs []monarch.Transaction
		var total int
		runWarn(cmd.Context(), "transactions.list", "failed to list transactions",
			[]string{"uses legacy Monarch GraphQL root field: allTransactions"},
			func(ctx context.Context, svc *monarch.Service) (map[string]any, error) {
				opts := monarch.ListTransactionsOptions{
					Limit:       limit,
					Offset:      offset,
					StartDate:   txStartDate,
					EndDate:     txEndDate,
					CategoryIDs: filterCategoryIDs,
					AccountIDs:  filterAccountIDs,
					TagIDs:      filterTagIDs,
				}
				if cmd.Flags().Changed("needs-review") {
					opts.NeedsReview = &filterNeedsReview
				}
				if cmd.Flags().Changed("has-notes") {
					opts.HasNotes = &filterHasNotes
				}
				if cmd.Flags().Changed("is-split") {
					opts.IsSplit = &filterIsSplit
				}
				if cmd.Flags().Changed("is-recurring") {
					opts.IsRecurring = &filterIsRecurring
				}
				if cmd.Flags().Changed("pending") {
					opts.Pending = &filterPending
				}
				if cmd.Flags().Changed("hide-from-reports") {
					opts.HideFromReports = &filterHideReports
				}
				opts.GoalIDs = filterGoalIDs

				t, tot, err := svc.ListTransactions(ctx, &opts)
				if err != nil {
					return nil, err
				}
				txs, total = t, tot
				return map[string]any{"transactions": t, "total": tot}, nil
			},
			func(_ map[string]any) {
				printTransactionTable(txs)
				fmt.Printf("\nTotal transactions: %d\n", total)
			})
	},
}

var transactionsSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search transactions",
	Long:  `Search transactions by text across merchant names, notes, categories, and raw bank-feed names. Scope with --from/--to and page with --limit/--offset. The server has no amount filter: pull candidates with --json and compare amounts client-side with a tolerance. Inspect hits with transactions show before mutating.`,
	Example: `  monarch transactions search "Amazon" --from 2026-01-01 --json
  monarch transactions search "MAPLE ROAST" --from 2026-07-01 --to 2026-07-31 --json`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var txs []monarch.Transaction
		var total int
		runWarn(cmd.Context(), "transactions.search", "failed to search transactions",
			[]string{"uses legacy Monarch GraphQL root field: allTransactions"},
			func(ctx context.Context, svc *monarch.Service) (map[string]any, error) {
				t, tot, err := svc.ListTransactions(ctx, &monarch.ListTransactionsOptions{
					Limit:     limit,
					Offset:    offset,
					Search:    args[0],
					StartDate: txStartDate,
					EndDate:   txEndDate,
				})
				if err != nil {
					return nil, err
				}
				txs, total = t, tot
				return map[string]any{"transactions": t, "total": tot}, nil
			},
			func(_ map[string]any) {
				printTransactionTable(txs)
				fmt.Printf("\nTotal matches: %d\n", total)
			})
	},
}

var transactionsDuplicatesCmd = &cobra.Command{
	Use:     "duplicates",
	Short:   "Find duplicate transactions",
	Long:    `Fetch today through end of month and return every member of groups sharing date, amount, raw feed name, and account. Inspect each member with transactions show, keep one, and remove the other with transactions delete --dry-run then --confirm.`,
	Example: `  monarch transactions duplicates --json`,
	Run: func(cmd *cobra.Command, args []string) {
		runWarn(cmd.Context(), "transactions.duplicates", "failed to find duplicates",
			[]string{"uses legacy Monarch GraphQL root field: allTransactions"},
			func(ctx context.Context, svc *monarch.Service) ([]monarch.Transaction, error) {
				now := time.Now()
				startDate := now.Format("2006-01-02")
				endDate := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
				return svc.GetDuplicateTransactions(ctx, startDate, endDate)
			},
			func(txs []monarch.Transaction) {
				fmt.Printf("%-12s %-20s %10s %s\n", "DATE", "MERCHANT", "AMOUNT", "ID")
				for _, t := range txs {
					fmt.Printf("%-12s %-20s %10.2f %s\n", t.Date, t.Merchant, t.Amount, t.ID)
				}
			})
	},
}

var transactionsUpdateCmd = &cobra.Command{
	Use:   "update <transaction-id>",
	Short: "Update a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.update", "failed to update transaction", safety.TierMutation, func() (mutation, *errors.Error) {
			var notes *string
			if cmd.Flags().Changed("notes") {
				notes = &txNotes
			}
			var categoryID *string
			if cmd.Flags().Changed("category") {
				categoryID = &txCategoryID
			}
			var amount *float64
			if cmd.Flags().Changed("amount") {
				amount = &txAmount
			}
			var date *string
			if cmd.Flags().Changed("date") {
				date = &txDate
			}
			var merchantName *string
			if cmd.Flags().Changed("merchant") {
				merchantName = &txMerchant
			}
			var hideFromReports *bool
			if cmd.Flags().Changed("hide-from-reports") {
				hideFromReports = &txHideFromReports
			}
			var needsReview *bool
			if cmd.Flags().Changed("needs-review") {
				needsReview = &txNeedsReview
			}
			if txMarkReviewed {
				f := false
				needsReview = &f
			}
			var tx *monarch.Transaction
			return mutation{
				resourceID: id,
				planAfter:  map[string]any{"notes": notes, "categoryId": categoryID, "amount": amount, "date": date, "merchant": merchantName, "hideFromReports": hideFromReports, "needsReview": needsReview},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					updated, err := svc.UpdateTransaction(ctx, id, notes, categoryID, amount, date, merchantName, hideFromReports, needsReview)
					if err != nil {
						return nil, err
					}
					tx = updated
					return updated, nil
				},
				human: func() { fmt.Printf("Successfully updated transaction %s.\n", tx.ID) },
			}, nil
		})
	},
}

var transactionsDeleteCmd = &cobra.Command{
	Use:   "delete <transaction-id>",
	Short: "Delete a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.delete", "failed to delete transaction", safety.TierDestructive, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.DeleteTransaction(ctx, id); err != nil {
						return nil, err
					}
					return map[string]string{"status": "deleted"}, nil
				},
				human: func() { fmt.Printf("Successfully deleted transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a transaction (requires --confirm)",
	Long:  "Create a manual transaction. Use --dry-run --json to preview the account ID, notes, and other requested fields.",
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "transactions.create", "failed to create transaction", safety.TierMutation, func() (mutation, *errors.Error) {
			if txDate == "" {
				txDate = time.Now().Format("2006-01-02")
			}
			var tx *monarch.Transaction
			return mutation{
				planAfter: map[string]any{
					"accountId": txAccountID,
					"amount":    txAmount, "merchant": txMerchant,
					"date": txDate, "categoryId": txCategoryID,
					"notes": txNotes,
				},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					created, err := svc.CreateTransaction(ctx, txAmount, txMerchant, txDate, txCategoryID, txAccountID, txNotes)
					if err != nil {
						return nil, err
					}
					tx = created
					return created, nil
				},
				human: func() { fmt.Printf("Successfully created transaction %s.\n", tx.ID) },
			}, nil
		})
	},
}

var transactionsShowCmd = &cobra.Command{
	Use:   "show <transaction-id>",
	Short: "Show detailed information for a transaction",
	Example: `  monarch transactions search "Amazon" --json
  monarch transactions show <transaction-id> --json`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "transactions.show", "failed to get transaction",
			func(ctx context.Context, svc *monarch.Service) (*monarch.Transaction, error) {
				return svc.GetTransaction(ctx, args[0])
			},
			func(tx *monarch.Transaction) {
				fmt.Printf("ID:       %s\n", tx.ID)
				fmt.Printf("Date:     %s\n", tx.Date)
				fmt.Printf("Merchant: %s\n", tx.Merchant)
				fmt.Printf("Category: %s\n", tx.Category)
				fmt.Printf("Amount:   %.2f\n", tx.Amount)
				fmt.Printf("Notes:    %s\n", tx.Notes)
			})
	},
}

var transactionsSummaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Get transaction summary",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "transactions.summary", "failed to get transaction summary",
			func(ctx context.Context, svc *monarch.Service) (*monarch.TransactionSummaryResult, error) {
				return svc.GetTransactionsSummary(ctx, txStartDate, txEndDate)
			},
			func(_ *monarch.TransactionSummaryResult) {
				fmt.Println("Transaction Summary")
			})
	},
}

func printTransactionTable(txs []monarch.Transaction) {
	fmt.Printf("%-12s %-20s %-15s %10s %s\n", "DATE", "MERCHANT", "CATEGORY", "AMOUNT", "NOTES")
	for i := range txs {
		t := &txs[i]
		fmt.Printf("%-12s %-20s %-15s %10.2f %s\n", t.Date, t.Merchant, t.Category, t.Amount, t.Notes)
	}
}

func configureTransactionCoreFlags() {
	transactionsListCmd.Flags().IntVar(&limit, "limit", 100, "maximum number of transactions to return")
	transactionsListCmd.Flags().IntVar(&offset, "offset", 0, "number of transactions to skip")
	transactionsListCmd.Flags().StringSliceVar(&filterCategoryIDs, "category-id", nil, "filter by category ID (repeatable)")
	transactionsListCmd.Flags().StringSliceVar(&filterAccountIDs, "account-id", nil, "filter by account ID (repeatable)")
	transactionsListCmd.Flags().StringSliceVar(&filterTagIDs, "tag-id", nil, "filter by tag ID (repeatable)")
	transactionsListCmd.Flags().BoolVar(&filterNeedsReview, "needs-review", false, "filter for transactions needing review")
	transactionsListCmd.Flags().BoolVar(&filterHasNotes, "has-notes", false, "filter for transactions with notes")
	transactionsListCmd.Flags().BoolVar(&filterIsSplit, "is-split", false, "filter for split transactions")
	transactionsListCmd.Flags().BoolVar(&filterIsRecurring, "is-recurring", false, "filter for recurring transactions")
	transactionsListCmd.Flags().BoolVar(&filterPending, "pending", false, "filter by pending status")
	transactionsListCmd.Flags().BoolVar(&filterHideReports, "hide-from-reports", false, "filter by hide-from-reports status")
	transactionsListCmd.Flags().StringSliceVar(&filterGoalIDs, "goal-id", nil, "filter by goal ID (repeatable)")

	transactionsSearchCmd.Flags().IntVar(&limit, "limit", 100, "maximum number of transactions to return")
	transactionsSearchCmd.Flags().IntVar(&offset, "offset", 0, "number of transactions to skip")

	transactionsUpdateCmd.Flags().StringVar(&txNotes, "notes", "", "transaction notes")
	transactionsUpdateCmd.Flags().StringVar(&txCategoryID, "category", "", "transaction category ID")
	transactionsUpdateCmd.Flags().Float64Var(&txAmount, "amount", 0, "transaction amount")
	transactionsUpdateCmd.Flags().StringVar(&txDate, "date", "", "transaction date (YYYY-MM-DD)")
	transactionsUpdateCmd.Flags().StringVar(&txMerchant, "merchant", "", "merchant name")
	transactionsUpdateCmd.Flags().BoolVar(&txHideFromReports, "hide-from-reports", false, "hide transaction from reports")
	transactionsUpdateCmd.Flags().BoolVar(&txNeedsReview, "needs-review", false, "mark transaction as needing review")
	transactionsUpdateCmd.Flags().BoolVar(&txMarkReviewed, "mark-reviewed", false, "mark transaction as reviewed (shortcut for --needs-review=false)")

	transactionsCreateCmd.Flags().Float64Var(&txAmount, "amount", 0, "transaction amount")
	transactionsCreateCmd.Flags().StringVar(&txMerchant, "merchant", "", "merchant name")
	transactionsCreateCmd.Flags().StringVar(&txDate, "date", "", "transaction date (YYYY-MM-DD)")
	transactionsCreateCmd.Flags().StringVar(&txCategoryID, "category", "", "category ID")
	transactionsCreateCmd.Flags().StringVar(&txAccountID, "account", "", "account ID")
	transactionsCreateCmd.Flags().StringVar(&txNotes, "notes", "", "transaction notes")
	transactionsCreateCmd.MarkFlagRequired("amount")   //nolint:errcheck // flag registered above
	transactionsCreateCmd.MarkFlagRequired("merchant") //nolint:errcheck // flag registered above
	transactionsCreateCmd.MarkFlagRequired("category") //nolint:errcheck // flag registered above
}

func init() {
	transactionsCmd.PersistentFlags().StringVar(&txStartDate, "from", "", "start date (YYYY-MM-DD)")
	transactionsCmd.PersistentFlags().StringVar(&txEndDate, "to", "", "end date (YYYY-MM-DD)")

	configureTransactionCoreFlags()
	configureTransactionSplitFlags()
	configureTransactionTagFlags()
	configureTransactionAttachmentFlags()

	transactionsTagsCmd.AddCommand(transactionsTagsSetCmd)
	transactionsTagsCmd.AddCommand(transactionsTagsAddCmd)
	transactionsTagsCmd.AddCommand(transactionsTagsClearCmd)
	transactionsCmd.AddCommand(transactionsTagsCmd)

	transactionsAttachmentsCmd.AddCommand(transactionsAttachmentsListCmd)
	transactionsAttachmentsCmd.AddCommand(transactionsAttachmentsShowCmd)
	transactionsAttachmentsCmd.AddCommand(transactionsAttachmentsUploadCmd)
	transactionsAttachmentsCmd.AddCommand(transactionsAttachmentsDownloadCmd)
	transactionsAttachmentsCmd.AddCommand(transactionsAttachmentsDeleteCmd)
	transactionsCmd.AddCommand(transactionsAttachmentsCmd)

	transactionsGoalCmd.AddCommand(transactionsGoalLinkCmd)
	transactionsGoalCmd.AddCommand(transactionsGoalUnlinkCmd)
	transactionsCmd.AddCommand(transactionsGoalCmd)

	transactionsCmd.AddCommand(transactionsListCmd)
	transactionsCmd.AddCommand(transactionsSearchCmd)
	transactionsCmd.AddCommand(transactionsShowCmd)
	transactionsCmd.AddCommand(transactionsSummaryCmd)
	transactionsCmd.AddCommand(transactionsDuplicatesCmd)
	transactionsCmd.AddCommand(transactionsSplitsCmd)
	transactionsCmd.AddCommand(transactionsExportCmd)
	transactionsCmd.AddCommand(transactionsUpdateCmd)
	transactionsCmd.AddCommand(transactionsDeleteCmd)
	transactionsCmd.AddCommand(transactionsCreateCmd)
	transactionsCmd.AddCommand(transactionsSplitCmd)
	transactionsCmd.AddCommand(transactionsUnsplitCmd)
	transactionsCmd.AddCommand(transactionsBulkCategorizeCmd)
	RootCmd.AddCommand(transactionsCmd)
}
