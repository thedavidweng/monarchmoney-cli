package monarch

import (
	"context"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var (
	GetSavingsGoalBudgetsQuery  = queries.Get("goals/budgets.graphql")
	GetGoalBudgetAmountsQuery   = queries.Get("goals/budget_amounts.graphql")
	SetGoalBudgetAmountMutation = queries.Get("goals/budget_amount_set.graphql")
	GetGoalContributionsQuery   = queries.Get("goals/contributions.graphql")
)

type SavingsGoalBudget struct {
	ID         string  `json:"id"`
	GoalID     string  `json:"goal_id"`
	GoalName   string  `json:"goal_name"`
	GoalType   string  `json:"goal_type"`
	GoalStatus string  `json:"goal_status"`
	Month      string  `json:"month"`
	Planned    float64 `json:"planned"`
	Actual     float64 `json:"actual"`
	Remaining  float64 `json:"remaining"`
}

func (s *Service) ListSavingsGoalBudgets(ctx context.Context, startDate, endDate string) ([]SavingsGoalBudget, error) {
	var resp struct {
		SavingsGoalMonthlyBudgetAmounts []struct {
			ID          string `json:"id"`
			SavingsGoal struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				Type   string `json:"type"`
				Status string `json:"status"`
			} `json:"savingsGoal"`
			MonthlyAmounts []struct {
				Month           string  `json:"month"`
				PlannedAmount   float64 `json:"plannedAmount"`
				ActualAmount    float64 `json:"actualAmount"`
				RemainingAmount float64 `json:"remainingAmount"`
			} `json:"monthlyAmounts"`
		} `json:"savingsGoalMonthlyBudgetAmounts"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "GetSavingsGoals",
		Query:         GetSavingsGoalBudgetsQuery,
		Variables: map[string]any{
			"startDate": startDate,
			"endDate":   endDate,
		},
	}, &resp)
	if err != nil {
		return nil, err
	}

	budgets := make([]SavingsGoalBudget, 0)
	for _, item := range resp.SavingsGoalMonthlyBudgetAmounts {
		for _, m := range item.MonthlyAmounts {
			budgets = append(budgets, SavingsGoalBudget{
				ID:         item.ID,
				GoalID:     item.SavingsGoal.ID,
				GoalName:   item.SavingsGoal.Name,
				GoalType:   item.SavingsGoal.Type,
				GoalStatus: item.SavingsGoal.Status,
				Month:      m.Month,
				Planned:    m.PlannedAmount,
				Actual:     m.ActualAmount,
				Remaining:  m.RemainingAmount,
			})
		}
	}
	return budgets, nil
}

type GoalBudgetAmount struct {
	ID        string  `json:"id"`
	Month     string  `json:"month"`
	Planned   float64 `json:"planned"`
	Actual    float64 `json:"actual"`
	Remaining float64 `json:"remaining"`
}

func (s *Service) GetGoalBudgetAmounts(ctx context.Context, goalID, startMonth, endMonth string) ([]GoalBudgetAmount, error) {
	var resp struct {
		SavingsGoal *struct {
			MonthlyBudgetAmounts []struct {
				ID              string  `json:"id"`
				Month           string  `json:"month"`
				PlannedAmount   float64 `json:"plannedAmount"`
				ActualAmount    float64 `json:"actualAmount"`
				RemainingAmount float64 `json:"remainingAmount"`
			} `json:"monthlyBudgetAmounts"`
		} `json:"savingsGoal"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Common_SavingsGoalBudgetAmounts",
		Query:         GetGoalBudgetAmountsQuery,
		Variables: map[string]any{
			"goalId": goalID, "startMonth": startMonth, "endMonth": endMonth,
		},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.SavingsGoal == nil {
		return []GoalBudgetAmount{}, nil
	}
	out := make([]GoalBudgetAmount, 0, len(resp.SavingsGoal.MonthlyBudgetAmounts))
	for _, m := range resp.SavingsGoal.MonthlyBudgetAmounts {
		out = append(out, GoalBudgetAmount{
			ID: m.ID, Month: m.Month,
			Planned: m.PlannedAmount, Actual: m.ActualAmount, Remaining: m.RemainingAmount,
		})
	}
	return out, nil
}

type GoalContributionAccount struct {
	AccountID   string  `json:"account_id"`
	AccountName string  `json:"account_name"`
	Planned     float64 `json:"planned"`
	Actual      float64 `json:"actual"`
	Remaining   float64 `json:"remaining"`
}

type GoalContributionMonth struct {
	Month          string                    `json:"month"`
	TotalPlanned   float64                   `json:"total_planned"`
	TotalActual    float64                   `json:"total_actual"`
	TotalRemaining float64                   `json:"total_remaining"`
	Accounts       []GoalContributionAccount `json:"accounts"`
}

type GoalContributions struct {
	GoalID   string                  `json:"goal_id"`
	GoalName string                  `json:"goal_name"`
	Months   []GoalContributionMonth `json:"months"`
}

func (s *Service) GetGoalContributions(ctx context.Context, goalID, startMonth, endMonth string) (*GoalContributions, error) {
	var resp struct {
		SavingsGoal *struct {
			ID                   string `json:"id"`
			Name                 string `json:"name"`
			MonthlyBudgetAmounts []struct {
				Month                string  `json:"month"`
				TotalPlannedAmount   float64 `json:"totalPlannedAmount"`
				TotalActualAmount    float64 `json:"totalActualAmount"`
				TotalRemainingAmount float64 `json:"totalRemainingAmount"`
				AccountBreakdown     []struct {
					Account struct {
						ID          string `json:"id"`
						DisplayName string `json:"displayName"`
					} `json:"account"`
					PlannedAmount   float64 `json:"plannedAmount"`
					ActualAmount    float64 `json:"actualAmount"`
					RemainingAmount float64 `json:"remainingAmount"`
				} `json:"accountBreakdown"`
			} `json:"monthlyBudgetAmounts"`
		} `json:"savingsGoal"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "GetSavingsGoalContributions",
		Query:         GetGoalContributionsQuery,
		Variables:     map[string]any{"id": goalID, "startMonth": startMonth, "endMonth": endMonth},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.SavingsGoal == nil {
		return nil, errors.New(errors.ResourceNotFound, "goal not found", errors.CatAPI, false, nil)
	}
	out := &GoalContributions{GoalID: resp.SavingsGoal.ID, GoalName: resp.SavingsGoal.Name}
	for _, m := range resp.SavingsGoal.MonthlyBudgetAmounts {
		month := GoalContributionMonth{
			Month: m.Month, TotalPlanned: m.TotalPlannedAmount,
			TotalActual: m.TotalActualAmount, TotalRemaining: m.TotalRemainingAmount,
		}
		for _, a := range m.AccountBreakdown {
			month.Accounts = append(month.Accounts, GoalContributionAccount{
				AccountID: a.Account.ID, AccountName: a.Account.DisplayName,
				Planned: a.PlannedAmount, Actual: a.ActualAmount, Remaining: a.RemainingAmount,
			})
		}
		if month.Accounts == nil {
			month.Accounts = []GoalContributionAccount{}
		}
		out.Months = append(out.Months, month)
	}
	if out.Months == nil {
		out.Months = []GoalContributionMonth{}
	}
	return out, nil
}

func (s *Service) SetGoalContribution(ctx context.Context, goalID, accountID string, amount float64) (*Goal, error) {
	var resp struct {
		UpdateSavingsGoal struct {
			SavingsGoal *rawGoal       `json:"savingsGoal"`
			Errors      []payloadError `json:"errors"`
		} `json:"updateSavingsGoal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_UpdateSavingsGoal",
		Query:         UpdateGoalMutation,
		Variables: map[string]any{"input": map[string]any{
			"id": goalID,
			"accountBudgetAmounts": []any{
				map[string]any{"accountId": accountID, "amount": amount},
			},
		}},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.UpdateSavingsGoal.Errors, "failed to set goal contribution"); apiErr != nil {
		return nil, apiErr
	}
	if resp.UpdateSavingsGoal.SavingsGoal == nil {
		return nil, errors.New(errors.APISchemaChanged, "goal contribution response missing savingsGoal", errors.CatAPI, false, nil)
	}
	return toGoal(resp.UpdateSavingsGoal.SavingsGoal), nil
}

func (s *Service) SetGoalBudgetAmount(ctx context.Context, goalID, month string, amount float64, applyToFuture bool, accountID string) error {
	input := map[string]any{
		"savingsGoalId": goalID, "month": month,
		"amount": amount, "applyToFuture": applyToFuture,
	}
	if accountID != "" {
		input["accountId"] = accountID
	}
	var resp struct {
		SetSavingsGoalBudgetAmount struct {
			Success bool           `json:"success"`
			Errors  []payloadError `json:"errors"`
		} `json:"setSavingsGoalBudgetAmount"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_SetSavingsGoalBudgetAmount",
		Query:         SetGoalBudgetAmountMutation,
		Variables:     map[string]any{"input": input},
	}, &resp)
	if err != nil {
		return err
	}
	if apiErr := payloadErrorsToError(resp.SetSavingsGoalBudgetAmount.Errors, "failed to set goal budget amount"); apiErr != nil {
		return apiErr
	}
	if !resp.SetSavingsGoalBudgetAmount.Success {
		return errors.New(errors.APIError, "failed to set goal budget amount", errors.CatAPI, false, nil)
	}
	return nil
}
