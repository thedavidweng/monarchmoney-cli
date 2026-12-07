package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/output"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var transactionsTagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "Manage transaction tags",
}

var transactionsTagsSetCmd = &cobra.Command{
	Use:   "set <transaction-id>",
	Short: "Set tags for a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.tags.set", "failed to set transaction tags", safety.TierMutation, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				planAfter:  map[string]any{"tag_ids": tagIDs},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.SetTransactionTags(ctx, id, tagIDs); err != nil {
						return nil, err
					}
					return map[string]string{"status": "tags set"}, nil
				},
				human: func() { fmt.Printf("Successfully set tags for transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsTagsClearCmd = &cobra.Command{
	Use:   "clear <transaction-id>",
	Short: "Clear all tags for a transaction (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "transactions.tags.clear", "failed to clear transaction tags", safety.TierMutation, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.SetTransactionTags(ctx, id, []string{}); err != nil {
						return nil, err
					}
					return map[string]string{"status": "tags cleared"}, nil
				},
				human: func() { fmt.Printf("Successfully cleared tags for transaction %s.\n", id) },
			}, nil
		})
	},
}

var transactionsTagsAddCmd = &cobra.Command{
	Use:   "add <transaction-id>",
	Short: "Add tags to a transaction (appending to existing tags) (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		start := time.Now()
		renderer := output.NewRenderer(nil, nil, jsonMode, pretty)
		id := args[0]

		if err := safety.Check(safety.TierMutation, readOnly, dryRun, confirm); err != nil {
			handleError(renderer, "transactions.tags.add", err, start)
			return
		}

		if len(tagIDs) == 0 {
			handleError(renderer, "transactions.tags.add", errors.New(errors.InvalidArguments, "--tag is required", errors.CatValidation, false, nil), start)
			return
		}

		deps, ok := newDeps(renderer, "transactions.tags.add", start)
		if !ok {
			return
		}
		svc := deps.Service

		tx, err := svc.GetTransaction(cmd.Context(), id)
		if err != nil {
			handleError(renderer, "transactions.tags.add", errors.New(errors.APIError, "failed to fetch current transaction", errors.CatAPI, false, err), start)
			return
		}

		existingTagIDs := make(map[string]bool)
		newTagIDs := []string{}

		for _, t := range tx.Tags {
			existingTagIDs[t.ID] = true
			newTagIDs = append(newTagIDs, t.ID)
		}

		for _, tid := range tagIDs {
			if !existingTagIDs[tid] {
				newTagIDs = append(newTagIDs, tid)
			}
		}

		if dryRun {
			plan := safety.NewPlan()
			plan.Add("transactions.tags.add", id, nil, map[string]any{"tag_ids": newTagIDs})
			env := output.NewEnvelope("transactions.tags.add", profile, output.SchemaVersion, requestID, plan, time.Since(start))
			renderer.RenderSuccess(env)
			return
		}

		data, err := deps.Mutate("transactions.tags.add", id, func() (any, error) {
			if err := svc.SetTransactionTags(cmd.Context(), id, newTagIDs); err != nil {
				return nil, err
			}
			return map[string]string{"status": "tags added"}, nil
		}, "failed to add transaction tags")
		if err != nil {
			return
		}

		if jsonMode {
			env := output.NewEnvelope("transactions.tags.add", profile, output.SchemaVersion, requestID, data, time.Since(start))
			renderer.RenderSuccess(env)
		} else {
			fmt.Printf("Successfully added tags to transaction %s.\n", id)
		}
	},
}

func configureTransactionTagFlags() {
	transactionsTagsSetCmd.Flags().StringSliceVar(&tagIDs, "tag", []string{}, "tag IDs to set")
	transactionsTagsSetCmd.MarkFlagRequired("tag") //nolint:errcheck // flag registered above

	transactionsTagsAddCmd.Flags().StringSliceVar(&tagIDs, "tag", []string{}, "tag IDs to add")
	transactionsTagsAddCmd.MarkFlagRequired("tag") //nolint:errcheck // flag registered above
}
