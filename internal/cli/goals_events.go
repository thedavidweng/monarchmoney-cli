package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var goalsEventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Manage goal events (contributions and withdrawals)",
}

var goalsEventsListCmd = &cobra.Command{
	Use:   "list <goal-id>",
	Short: "List events for a goal",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "goals.events.list", "failed to list goal events",
			func(ctx context.Context, svc *monarch.Service) ([]*monarch.GoalEvent, error) {
				return svc.ListGoalEvents(ctx, args[0])
			},
			func(events []*monarch.GoalEvent) {
				fmt.Printf("%-20s %-12s %10s %-10s %s\n", "ID", "DATE", "AMOUNT", "TYPE", "NOTES")
				for _, e := range events {
					fmt.Printf("%-20s %-12s %10.2f %-10s %s\n", e.ID, e.Date, e.Amount, e.Type, e.Notes)
				}
			})
	},
}

var goalsEventsContributeCmd = &cobra.Command{
	Use:     "contribute <goal-id>",
	Short:   "Contribute to a goal from an account (requires --confirm)",
	Long:    `Move money now: records a contribution event from an account into the goal. Contrast goals contributions set, which only plans the monthly funding amount, and goals budget set, which only sets the monthly budget target.`,
	Example: `  monarch goals events contribute <goal-id> --account <account-id> --amount 100 --dry-run --json`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.events.contribute", "failed to contribute to goal", safety.TierMutation, func() (mutation, *errors.Error) {
			var date, notes *string
			after := map[string]any{"account": goalAccountID, "amount": goalAmount}
			if cmd.Flags().Changed("date") {
				date = &goalDate
				after["date"] = goalDate
			}
			if cmd.Flags().Changed("notes") {
				notes = &goalNotes
				after["notes"] = goalNotes
			}
			var event *monarch.GoalEvent
			return mutation{
				resourceID: id,
				planAfter:  after,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					created, err := svc.ContributeToGoal(ctx, id, goalAccountID, goalAmount, date, notes)
					if err != nil {
						return nil, err
					}
					event = created
					return created, nil
				},
				human: func() { fmt.Printf("Contributed %.2f to goal %s (event %s).\n", event.Amount, id, event.ID) },
			}, nil
		})
	},
}

var goalsEventsWithdrawCmd = &cobra.Command{
	Use:     "withdraw <goal-id>",
	Short:   "Withdraw from a goal to an account (requires --confirm)",
	Long:    `Move money now: records a withdrawal event out of the goal. Planning-only counterparts are goals contributions set and goals budget set.`,
	Example: `  monarch goals events withdraw <goal-id> --account <account-id> --amount 50 --dry-run --json`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.events.withdraw", "failed to withdraw from goal", safety.TierMutation, func() (mutation, *errors.Error) {
			var date, notes *string
			after := map[string]any{"account": goalAccountID, "amount": goalAmount}
			if cmd.Flags().Changed("date") {
				date = &goalDate
				after["date"] = goalDate
			}
			if cmd.Flags().Changed("notes") {
				notes = &goalNotes
				after["notes"] = goalNotes
			}
			var event *monarch.GoalEvent
			return mutation{
				resourceID: id,
				planAfter:  after,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					created, err := svc.WithdrawFromGoal(ctx, id, goalAccountID, goalAmount, date, notes)
					if err != nil {
						return nil, err
					}
					event = created
					return created, nil
				},
				human: func() { fmt.Printf("Withdrew %.2f from goal %s (event %s).\n", event.Amount, id, event.ID) },
			}, nil
		})
	},
}

var goalsEventsUpdateCmd = &cobra.Command{
	Use:   "update <event-id>",
	Short: "Update a goal event (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.events.update", "failed to update goal event", safety.TierMutation, func() (mutation, *errors.Error) {
			var date, notes *string
			after := map[string]any{}
			if cmd.Flags().Changed("date") {
				date = &goalDate
				after["date"] = goalDate
			}
			if cmd.Flags().Changed("notes") {
				notes = &goalNotes
				after["notes"] = goalNotes
			}
			if len(after) == 0 {
				return mutation{}, errors.New(errors.InvalidArguments, "at least one of --date, --notes is required", errors.CatValidation, false, nil)
			}
			var event *monarch.GoalEvent
			return mutation{
				resourceID: id,
				planAfter:  after,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					updated, err := svc.UpdateGoalEvent(ctx, id, date, notes)
					if err != nil {
						return nil, err
					}
					event = updated
					return updated, nil
				},
				human: func() { fmt.Printf("Successfully updated goal event %s.\n", event.ID) },
			}, nil
		})
	},
}

var goalsEventsDeleteCmd = &cobra.Command{
	Use:   "delete <event-id>",
	Short: "Delete a goal event (requires --confirm)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.events.delete", "failed to delete goal event", safety.TierDestructive, func() (mutation, *errors.Error) {
			return mutation{
				resourceID: id,
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.DeleteGoalEvent(ctx, id); err != nil {
						return nil, err
					}
					return map[string]string{"status": "deleted"}, nil
				},
				human: func() { fmt.Printf("Successfully deleted goal event %s.\n", id) },
			}, nil
		})
	},
}

func bindGoalEventMoneyFlags(cmd *cobra.Command, amountHelp string) {
	cmd.Flags().StringVar(&goalAccountID, "account", "", "account ID")
	cmd.Flags().Float64Var(&goalAmount, "amount", 0, amountHelp)
	cmd.Flags().StringVar(&goalDate, "date", "", "date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&goalNotes, "notes", "", "notes")
	cmd.MarkFlagRequired("account") //nolint:errcheck // flag registered above
	cmd.MarkFlagRequired("amount")  //nolint:errcheck // flag registered above
}
