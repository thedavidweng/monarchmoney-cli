package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var goalsBudgetsCmd = &cobra.Command{
	Use:   "budgets",
	Short: "List savings goal monthly budget amounts",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "goals.budgets", "failed to list goal budgets",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.SavingsGoalBudget, error) {
				start, end, verr := goalsBudgetRange()
				if verr != nil {
					return nil, verr
				}
				return svc.ListSavingsGoalBudgets(ctx, start, end)
			},
			func(budgets []monarch.SavingsGoalBudget) {
				fmt.Printf("%-20s %-20s %-10s %10s %10s %10s\n", "GOAL", "MONTH", "STATUS", "PLANNED", "ACTUAL", "REMAINING")
				for _, b := range budgets {
					fmt.Printf("%-20s %-20s %-10s %10.2f %10.2f %10.2f\n", b.GoalName, b.Month, b.GoalStatus, b.Planned, b.Actual, b.Remaining)
				}
			})
	},
}

var goalsBudgetCmd = &cobra.Command{
	Use:   "budget <goal-id>",
	Short: "Show monthly budget amounts for a goal",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "goals.budget", "failed to get goal budget amounts",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.GoalBudgetAmount, error) {
				start, end, verr := goalsBudgetRange()
				if verr != nil {
					return nil, verr
				}
				return svc.GetGoalBudgetAmounts(ctx, args[0], start, end)
			},
			func(amounts []monarch.GoalBudgetAmount) {
				fmt.Printf("%-12s %10s %10s %10s\n", "MONTH", "PLANNED", "ACTUAL", "REMAINING")
				for _, a := range amounts {
					fmt.Printf("%-12s %10.2f %10.2f %10.2f\n", a.Month, a.Planned, a.Actual, a.Remaining)
				}
			})
	},
}

var goalsContributionsCmd = &cobra.Command{
	Use:   "contributions <goal-id>",
	Short: "Show a goal's budgeted contributions broken down by funding account",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "goals.contributions", "failed to get goal contributions",
			func(ctx context.Context, svc *monarch.Service) (*monarch.GoalContributions, error) {
				start, end, verr := goalsBudgetRange()
				if verr != nil {
					return nil, verr
				}
				return svc.GetGoalContributions(ctx, args[0], start, end)
			},
			func(contrib *monarch.GoalContributions) {
				fmt.Printf("Goal: %s (%s)\n", contrib.GoalName, contrib.GoalID)
				for _, m := range contrib.Months {
					fmt.Printf("Month %s: planned %.2f actual %.2f remaining %.2f\n", m.Month, m.TotalPlanned, m.TotalActual, m.TotalRemaining)
					for _, a := range m.Accounts {
						fmt.Printf("  %-30s %10.2f %10.2f %10.2f\n", a.AccountName, a.Planned, a.Actual, a.Remaining)
					}
				}
			})
	},
}

var goalsContributionsSetCmd = &cobra.Command{
	Use:     "set <goal-id>",
	Short:   "Set the budgeted monthly contribution to a goal from one funding account (requires --confirm)",
	Long:    `Plan funding: sets how much one account should contribute per month (0 removes it). Moves no money; use goals events contribute for an actual transfer.`,
	Example: `  monarch goals contributions set <goal-id> --account <account-id> --amount 200 --dry-run --json`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.contributions.set", "failed to set goal contribution", safety.TierMutation, func() (mutation, *errors.Error) {
			var goal *monarch.Goal
			return mutation{
				resourceID: id,
				planAfter:  map[string]any{"account": goalAccountID, "amount": goalAmount},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					updated, err := svc.SetGoalContribution(ctx, id, goalAccountID, goalAmount)
					if err != nil {
						return nil, err
					}
					goal = updated
					return updated, nil
				},
				human: func() {
					fmt.Printf("Set contribution for goal %s from account %s to %.2f.\n", goal.ID, goalAccountID, goalAmount)
				},
			}, nil
		})
	},
}

func goalsBudgetRange() (start, end string, verr *errors.Error) {
	var y, m int
	if monthStr != "" {
		parts := strings.Split(monthStr, "-")
		if len(parts) != 2 {
			return "", "", errors.New(errors.InvalidArguments, "invalid month format, use YYYY-MM", errors.CatValidation, false, nil)
		}
		y, _ = strconv.Atoi(parts[0])
		m, _ = strconv.Atoi(parts[1])
	} else {
		now := time.Now()
		y = now.Year()
		m = int(now.Month())
	}
	start = fmt.Sprintf("%04d-%02d-01", y, m)
	end = time.Date(y, time.Month(m+1), 0, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	return start, end, nil
}

var goalsBudgetSetCmd = &cobra.Command{
	Use:     "set <goal-id>",
	Short:   "Set a monthly budget amount for a goal (requires --confirm)",
	Long:    `Set the monthly budget target for a goal month. This plans the target only; use goals events contribute to move money and goals contributions set to plan per-account funding.`,
	Example: `  monarch goals budget set <goal-id> --month 2026-05 --amount 300 --dry-run --json`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		runMutation(cmd, "goals.budget.set", "failed to set goal budget amount", safety.TierMutation, func() (mutation, *errors.Error) {
			if monthStr == "" {
				return mutation{}, errors.New(errors.InvalidArguments, "--month is required (YYYY-MM)", errors.CatValidation, false, nil)
			}
			month := monthStr + "-01"
			return mutation{
				resourceID: id,
				planAfter:  map[string]any{"month": month, "amount": goalAmount, "apply_to_future": goalApplyFuture, "account": goalAccountID},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					if err := svc.SetGoalBudgetAmount(ctx, id, month, goalAmount, goalApplyFuture, goalAccountID); err != nil {
						return nil, err
					}
					return map[string]string{"status": "budget amount set"}, nil
				},
				human: func() { fmt.Printf("Successfully set budget amount for goal %s.\n", id) },
			}, nil
		})
	},
}
