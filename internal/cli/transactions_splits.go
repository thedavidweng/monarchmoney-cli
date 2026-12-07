package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"

	"github.com/thedavidweng/monarchmoney-cli/internal/audit"
	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/output"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var jsonUnmarshal = json.Unmarshal

var transactionsSplitsCmd = &cobra.Command{
	Use:   "splits <transaction-id>",
	Short: "Get splits for a transaction",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "transactions.splits", "failed to get splits",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.TransactionSplit, error) {
				return svc.GetTransactionSplits(ctx, args[0])
			},
			func(splits []monarch.TransactionSplit) {
				fmt.Printf("%-20s %10s %s\n", "CATEGORY", "AMOUNT", "NOTES")
				for _, s := range splits {
					fmt.Printf("%-20s %10.2f %s\n", s.Category, s.Amount, s.Notes)
				}
			})
	},
}

var transactionsUnsplitCmd = &cobra.Command{
	Use:   "unsplit <transaction-id>",
	Short: "Remove all splits from a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.unsplit", "failed to unsplit transaction", safety.TierMutation, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.UnsplitTransaction(ctx, id); err != nil {
						return nil, err
					}
					return map[string]string{"status": "unsplit"}, nil
				},
				human: func() { fmt.Printf("Successfully unsplit transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsGoalCmd = &cobra.Command{
	Use:   "goal",
	Short: "Link transactions to savings goals",
}

var transactionsGoalLinkCmd = &cobra.Command{
	Use:   "link <transaction-id>",
	Short: "Link a transaction to a savings goal (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.goal.link", "failed to link transaction to goal", safety.TierMutation, func() (mutation, *errors.Error) {
			if len(filterGoalIDs) == 0 || filterGoalIDs[0] == "" {
				return mutation{}, errors.New(errors.InvalidArguments, "--goal-id is required", errors.CatValidation, false, nil)
			}
			goalID := filterGoalIDs[0]
			return mutation{
				resourceID: id,
				planAfter:  map[string]string{"goal_id": goalID},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					tx, err := svc.GetTransaction(ctx, id)
					if err != nil {
						return nil, err
					}
					if err := svc.LinkTransactionToGoal(ctx, id, goalID, tx.AccountID); err != nil {
						return nil, err
					}
					return map[string]string{"status": "linked"}, nil
				},
				human: func() { fmt.Printf("Successfully linked transaction %s to goal %s.\n", id, goalID) },
			}, nil
		})
	},
}

var transactionsGoalUnlinkCmd = &cobra.Command{
	Use:   "unlink <transaction-id>",
	Short: "Remove the savings goal link from a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.goal.unlink", "failed to unlink transaction goal", safety.TierMutation, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.LinkTransactionToGoal(ctx, id, "", ""); err != nil {
						return nil, err
					}
					return map[string]string{"status": "unlinked"}, nil
				},
				human: func() { fmt.Printf("Successfully unlinked goal from transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsSplitCmd = &cobra.Command{
	Use:     "split <transaction-id>",
	Short:   "Split a transaction (requires --confirm)",
	Long:    `Replace a transaction with parts from a JSON file: an array of {amount, category_id, merchant_name, notes}. Fetch category IDs from categories list. Preview with --dry-run, remove all parts with transactions unsplit.`,
	Example: `  monarch transactions split <id> --file splits.json --dry-run --json`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.split", "failed to split transaction", safety.TierMutation, func() (mutation, *errors.Error) {
			data, err := os.ReadFile(splitFile)
			if err != nil {
				return mutation{}, errors.New(errors.ValidationFailed, "failed to read split file: "+err.Error(), errors.CatValidation, false, err)
			}
			var splits []monarch.SplitInput
			if err := jsonUnmarshal(data, &splits); err != nil {
				return mutation{}, errors.New(errors.ValidationFailed, "invalid split JSON: "+err.Error(), errors.CatValidation, false, err)
			}
			return mutation{
				resourceID: id,
				planAfter:  map[string]any{"splits": splits},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.UpdateTransactionSplits(ctx, id, splits); err != nil {
						return nil, err
					}
					return map[string]string{"status": "split updated"}, nil
				},
				human: func() { fmt.Printf("Successfully split transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export transactions",
	Run: func(cmd *cobra.Command, args []string) {
		start := time.Now()
		renderer := output.NewRenderer(nil, nil, jsonMode, pretty)

		compression := exportCompression
		if compression == "" {
			compression = "none"
		}
		if err := validateCompression(compression); err != nil {
			handleError(renderer, "transactions.export", errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err), start)
			return
		}
		gzipExport := compression == "gzip"
		if gzipExport && (format != "csv" || outputFile == "") {
			err := fmt.Errorf("--compression=gzip requires --format=csv and --output")
			handleError(renderer, "transactions.export", errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err), start)
			return
		}

		deps, ok := newDeps(renderer, "transactions.export", start)
		if !ok {
			return
		}
		svc := deps.Service

		opts := monarch.ListTransactionsOptions{
			Limit:     limit,
			Offset:    offset,
			StartDate: txStartDate,
			EndDate:   txEndDate,
			GoalIDs:   filterGoalIDs,
		}
		if cmd.Flags().Changed("has-notes") {
			opts.HasNotes = &filterHasNotes
		}
		if cmd.Flags().Changed("pending") {
			opts.Pending = &filterPending
		}
		if cmd.Flags().Changed("hide-from-reports") {
			opts.HideFromReports = &filterHideReports
		}

		txs, _, err := svc.ListTransactions(cmd.Context(), &opts)
		if err != nil {
			handleError(renderer, "transactions.export", wrapError(err, "failed to list transactions"), start)
			return
		}

		if format == "csv" {
			if outputFile == "" {
				if err := monarch.ExportTransactionsCSV(txs, os.Stdout); err != nil {
					handleError(renderer, "transactions.export", errors.New(errors.InternalError, "failed to export CSV", errors.CatInternal, false, err), start)
				}
				return
			}
			if gzipExport {
				if err := writeOutputFileAtomically(gzipOutputPath(outputFile), true, func(w io.Writer) error {
					return monarch.ExportTransactionsCSV(txs, w)
				}); err != nil {
					handleError(renderer, "transactions.export", errors.New(errors.InternalError, "failed to export CSV", errors.CatInternal, false, err), start)
					return
				}
				return
			}
			if err := writeOutputFileAtomically(outputFile, false, func(w io.Writer) error {
				return monarch.ExportTransactionsCSV(txs, w)
			}); err != nil {
				handleError(renderer, "transactions.export", errors.New(errors.InternalError, "failed to export CSV", errors.CatInternal, false, err), start)
				return
			}
		} else {
			if outputFile != "" {
				f, err := os.Create(outputFile)
				if err != nil {
					handleError(renderer, "transactions.export", errors.New(errors.InternalError, "failed to create output file", errors.CatInternal, false, err), start)
					return
				}
				if err := f.Close(); err != nil {
					handleError(renderer, "transactions.export", errors.New(errors.InternalError, "failed to close output file", errors.CatInternal, false, err), start)
					return
				}
			}
			env := output.NewEnvelope("transactions.export", profile, output.SchemaVersion, requestID, txs, time.Since(start))
			renderer.RenderSuccess(env)
		}
	},
}

var transactionsBulkCategorizeCmd = &cobra.Command{
	Use:     "bulk-categorize",
	Short:   "Apply a category to multiple transactions (requires --confirm)",
	Example: `  monarch transactions bulk-categorize --category-id <category-id> --id <tx-id> --dry-run --json`,
	Run: func(cmd *cobra.Command, args []string) {
		start := time.Now()
		renderer := output.NewRenderer(nil, nil, jsonMode, pretty)
		logger := audit.NewLogger()

		if len(bulkTxIDs) == 0 {
			handleError(renderer, "transactions.bulk-categorize", errors.New(errors.InvalidArguments, "at least one --id is required", errors.CatValidation, false, nil), start)
			return
		}
		if bulkCategoryID == "" {
			handleError(renderer, "transactions.bulk-categorize", errors.New(errors.InvalidArguments, "--category-id is required", errors.CatValidation, false, nil), start)
			return
		}

		if err := safety.Check(safety.TierMutation, readOnly, dryRun, confirm); err != nil {
			handleError(renderer, "transactions.bulk-categorize", err, start)
			return
		}

		if dryRun {
			plan := safety.NewPlan()
			for _, id := range bulkTxIDs {
				plan.Add("transactions.update", id, nil, map[string]any{"categoryId": bulkCategoryID, "markReviewed": bulkMarkReviewed})
			}
			env := output.NewEnvelope("transactions.bulk-categorize", profile, output.SchemaVersion, requestID, plan, time.Since(start))
			renderer.RenderSuccess(env)
			return
		}

		deps, ok := newDeps(renderer, "transactions.bulk-categorize", start)
		if !ok {
			return
		}
		svc := deps.Service

		var needsReview *bool
		if bulkMarkReviewed {
			f := false
			needsReview = &f
		}

		updateErrs := make([]error, len(bulkTxIDs))
		var group errgroup.Group
		group.SetLimit(4)
		for i, txID := range bulkTxIDs {
			i, txID := i, txID
			group.Go(func() error {
				_, err := svc.UpdateTransaction(cmd.Context(), txID, nil, &bulkCategoryID, nil, nil, nil, nil, needsReview)
				updateErrs[i] = err
				return nil
			})
		}
		_ = group.Wait()

		successes := 0
		var failures []string
		for i, err := range updateErrs {
			if err != nil {
				failures = append(failures, bulkTxIDs[i]+": "+err.Error())
			} else {
				successes++
			}
		}

		result := "success"
		if len(failures) > 0 && successes == 0 {
			result = "failure"
		} else if len(failures) > 0 {
			result = "partial"
		}
		logger.Log(&audit.Record{Command: "transactions.bulk-categorize", DryRun: dryRun, Confirmed: confirm, Profile: profile, Result: result}) //nolint:errcheck // best-effort audit

		if jsonMode {
			data := map[string]any{"total": len(bulkTxIDs), "successful": successes, "failed": len(failures), "errors": failures}
			env := output.NewEnvelope("transactions.bulk-categorize", profile, output.SchemaVersion, requestID, data, time.Since(start))
			renderer.RenderSuccess(env)
		} else {
			fmt.Printf("Bulk categorize: %d/%d successful.\n", successes, len(bulkTxIDs))
			for _, f := range failures {
				fmt.Printf("  FAILED: %s\n", f)
			}
		}
	},
}

func configureTransactionSplitFlags() {
	transactionsExportCmd.Flags().IntVar(&limit, "limit", 1000, "maximum number of transactions to export")
	transactionsExportCmd.Flags().IntVar(&offset, "offset", 0, "number of transactions to skip")
	transactionsExportCmd.Flags().StringVar(&format, "format", "json", "export format (json or csv)")
	must(transactionsExportCmd.RegisterFlagCompletionFunc("format", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"json", "csv"}, cobra.ShellCompDirectiveNoFileComp
	}))
	transactionsExportCmd.Flags().StringVar(&outputFile, "output", "", "output file path")
	transactionsExportCmd.Flags().StringVar(&exportCompression, "compression", "none", "file compression for CSV exports (none or gzip); gzip writes to OUTPUT.gz unless OUTPUT already ends in .gz")
	must(transactionsExportCmd.RegisterFlagCompletionFunc("compression", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"none", "gzip"}, cobra.ShellCompDirectiveNoFileComp
	}))
	transactionsExportCmd.Flags().BoolVar(&filterHasNotes, "has-notes", false, "only export transactions with notes")
	transactionsExportCmd.Flags().BoolVar(&filterPending, "pending", false, "filter by pending status")
	transactionsExportCmd.Flags().BoolVar(&filterHideReports, "hide-from-reports", false, "filter by hide-from-reports status")
	transactionsExportCmd.Flags().StringSliceVar(&filterGoalIDs, "goal-id", nil, "filter by goal ID (repeatable)")

	transactionsSplitCmd.Flags().StringVar(&splitFile, "file", "", "JSON file with split data")
	transactionsSplitCmd.MarkFlagRequired("file") //nolint:errcheck // flag registered above

	transactionsGoalLinkCmd.Flags().StringSliceVar(&filterGoalIDs, "goal-id", nil, "goal ID to link")

	transactionsBulkCategorizeCmd.Flags().StringSliceVar(&bulkTxIDs, "id", nil, "transaction IDs to categorize (repeatable)")
	transactionsBulkCategorizeCmd.Flags().StringVar(&bulkCategoryID, "category-id", "", "category ID to apply")
	transactionsBulkCategorizeCmd.Flags().BoolVar(&bulkMarkReviewed, "mark-reviewed", true, "also mark transactions as reviewed")
}
