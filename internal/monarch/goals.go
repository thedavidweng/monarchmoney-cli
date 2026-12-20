package monarch

import (
	"context"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var (
	GetGoalsQuery                = queries.Get("goals/list.graphql")
	GetGoalQuery                 = queries.Get("goals/show.graphql")
	CreateGoalMutation           = queries.Get("goals/create.graphql")
	UpdateGoalMutation           = queries.Get("goals/update.graphql")
	DeleteGoalMutation           = queries.Get("goals/delete.graphql")
	ArchiveGoalMutation          = queries.Get("goals/archive.graphql")
	UnarchiveGoalMutation        = queries.Get("goals/unarchive.graphql")
	UpdateGoalPrioritiesMutation = queries.Get("goals/priorities.graphql")
	LinkGoalAccountMutation      = queries.Get("goals/link_account.graphql")
)

type Goal struct {
	ID                                    string  `json:"id"`
	Type                                  string  `json:"type"`
	Name                                  string  `json:"name"`
	Status                                string  `json:"status"`
	Progress                              float64 `json:"progress"`
	CurrentBalance                        float64 `json:"current_balance"`
	TargetDate                            string  `json:"target_date"`
	TargetAmount                          float64 `json:"target_amount"`
	PlannedMonthlyContribution            float64 `json:"planned_monthly_contribution"`
	CurrentMonthPlannedContributionAmount float64 `json:"current_month_planned_contribution_amount"`
	SpendingTotal                         float64 `json:"spending_total"`
	NetContribution                       float64 `json:"net_contribution"`
	EstimatedMonthsUntilCompletion        int     `json:"estimated_months_until_completion"`
	ForecastedCompletionDate              string  `json:"forecasted_completion_date"`
	IsSinkingFund                         bool    `json:"is_sinking_fund"`
	Priority                              int     `json:"priority"`
}

func (s *Service) ListGoals(ctx context.Context) ([]Goal, error) {
	var resp struct {
		SavingsGoals []rawGoal `json:"savingsGoals"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Common_SavingsGoals",
		Query:         GetGoalsQuery,
	}, &resp)
	if err != nil {
		return nil, err
	}

	goals := make([]Goal, len(resp.SavingsGoals))
	for i := range resp.SavingsGoals {
		goals[i] = *toGoal(&resp.SavingsGoals[i])
	}
	return goals, nil
}

type rawGoal struct {
	ID                                    string  `json:"id"`
	Type                                  string  `json:"type"`
	Name                                  string  `json:"name"`
	Status                                string  `json:"status"`
	Progress                              float64 `json:"progress"`
	CurrentBalance                        float64 `json:"currentBalance"`
	TargetDate                            string  `json:"targetDate"`
	TargetAmount                          float64 `json:"targetAmount"`
	PlannedMonthlyContribution            float64 `json:"plannedMonthlyContribution"`
	CurrentMonthPlannedContributionAmount float64 `json:"currentMonthPlannedContributionAmount"`
	SpendingTotal                         float64 `json:"spendingTotal"`
	NetContribution                       float64 `json:"netContribution"`
	EstimatedMonthsUntilCompletion        int     `json:"estimatedMonthsUntilCompletion"`
	ForecastedCompletionDate              string  `json:"forecastedCompletionDate"`
	IsSinkingFund                         bool    `json:"isSinkingFund"`
	Priority                              int     `json:"priority"`
}

func toGoal(g *rawGoal) *Goal {
	return &Goal{
		ID:                                    g.ID,
		Type:                                  g.Type,
		Name:                                  g.Name,
		Status:                                g.Status,
		Progress:                              g.Progress,
		CurrentBalance:                        g.CurrentBalance,
		TargetDate:                            g.TargetDate,
		TargetAmount:                          g.TargetAmount,
		PlannedMonthlyContribution:            g.PlannedMonthlyContribution,
		CurrentMonthPlannedContributionAmount: g.CurrentMonthPlannedContributionAmount,
		SpendingTotal:                         g.SpendingTotal,
		NetContribution:                       g.NetContribution,
		EstimatedMonthsUntilCompletion:        g.EstimatedMonthsUntilCompletion,
		ForecastedCompletionDate:              g.ForecastedCompletionDate,
		IsSinkingFund:                         g.IsSinkingFund,
		Priority:                              g.Priority,
	}
}

func (s *Service) GetGoal(ctx context.Context, id string) (*Goal, error) {
	var resp struct {
		SavingsGoal *rawGoal `json:"savingsGoal"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Common_SavingsGoal",
		Query:         GetGoalQuery,
		Variables:     map[string]any{"id": id},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.SavingsGoal == nil {
		return nil, errors.New(errors.ResourceNotFound, "goal not found", errors.CatAPI, false, nil)
	}
	return toGoal(resp.SavingsGoal), nil
}

type GoalInput struct {
	Name                string
	Type                string
	TargetAmount        *float64
	TargetDate          *string
	MonthlyContribution *float64
	SinkingFund         *bool
	Priority            *int
}

func (s *Service) CreateGoal(ctx context.Context, input *GoalInput) (*Goal, error) {
	goal := map[string]any{"name": input.Name}
	if input.Type != "" {
		goal["type"] = input.Type
	}
	if input.TargetAmount != nil {
		goal["targetAmount"] = *input.TargetAmount
	}
	if input.TargetDate != nil {
		goal["targetDate"] = *input.TargetDate
	}
	if input.MonthlyContribution != nil {
		goal["plannedMonthlyContribution"] = *input.MonthlyContribution
	}
	if input.SinkingFund != nil {
		goal["isSinkingFund"] = *input.SinkingFund
	}
	if input.Priority != nil {
		goal["priority"] = *input.Priority
	}

	var resp struct {
		CreateSavingsGoals struct {
			SavingsGoals []struct {
				ID string `json:"id"`
			} `json:"savingsGoals"`
			Errors []payloadError `json:"errors"`
		} `json:"createSavingsGoals"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_CreateSavingsGoals",
		Query:         CreateGoalMutation,
		Variables:     map[string]any{"input": map[string]any{"goals": []any{goal}}},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.CreateSavingsGoals.Errors, "failed to create goal"); apiErr != nil {
		return nil, apiErr
	}
	if len(resp.CreateSavingsGoals.SavingsGoals) == 0 {
		return nil, errors.New(errors.APISchemaChanged, "goal creation response missing savingsGoals", errors.CatAPI, false, nil)
	}
	return s.GetGoal(ctx, resp.CreateSavingsGoals.SavingsGoals[0].ID)
}

type GoalUpdate struct {
	Name                *string
	Type                *string
	TargetAmount        *float64
	TargetDate          *string
	MonthlyContribution *float64
	SinkingFund         *bool
	Priority            *int
}

func (s *Service) UpdateGoal(ctx context.Context, id string, update *GoalUpdate) (*Goal, error) {
	input := map[string]any{"id": id}
	if update.Name != nil {
		input["name"] = *update.Name
	}
	if update.Type != nil {
		input["type"] = *update.Type
	}
	if update.TargetAmount != nil {
		input["targetAmount"] = *update.TargetAmount
	}
	if update.TargetDate != nil {
		input["targetDate"] = *update.TargetDate
	}
	if update.MonthlyContribution != nil {
		input["budgetToApplyToFutureMonths"] = *update.MonthlyContribution
	}
	if update.SinkingFund != nil {
		input["isSinkingFund"] = *update.SinkingFund
	}
	if update.Priority != nil {
		input["priority"] = *update.Priority
	}

	var resp struct {
		UpdateSavingsGoal struct {
			SavingsGoal *rawGoal       `json:"savingsGoal"`
			Errors      []payloadError `json:"errors"`
		} `json:"updateSavingsGoal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_UpdateSavingsGoal",
		Query:         UpdateGoalMutation,
		Variables:     map[string]any{"input": input},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.UpdateSavingsGoal.Errors, "failed to update goal"); apiErr != nil {
		return nil, apiErr
	}
	if resp.UpdateSavingsGoal.SavingsGoal == nil {
		return nil, errors.New(errors.APISchemaChanged, "goal update response missing savingsGoal", errors.CatAPI, false, nil)
	}
	return toGoal(resp.UpdateSavingsGoal.SavingsGoal), nil
}

func (s *Service) DeleteGoal(ctx context.Context, id string) error {
	var resp struct {
		DeleteSavingsGoal struct {
			Success bool           `json:"success"`
			Errors  []payloadError `json:"errors"`
		} `json:"deleteSavingsGoal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_DeleteSavingsGoal",
		Query:         DeleteGoalMutation,
		Variables:     map[string]any{"input": map[string]any{"id": id}},
	}, &resp)
	if err != nil {
		return err
	}
	if apiErr := payloadErrorsToError(resp.DeleteSavingsGoal.Errors, "failed to delete goal"); apiErr != nil {
		return apiErr
	}
	if !resp.DeleteSavingsGoal.Success {
		return errors.New(errors.APIError, "failed to delete goal", errors.CatAPI, false, nil)
	}
	return nil
}

func (s *Service) ArchiveGoal(ctx context.Context, id string) (*Goal, error) {
	var resp struct {
		ArchiveSavingsGoal struct {
			SavingsGoal *rawGoal       `json:"savingsGoal"`
			Errors      []payloadError `json:"errors"`
		} `json:"archiveSavingsGoal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_ArchiveSavingsGoal",
		Query:         ArchiveGoalMutation,
		Variables:     map[string]any{"input": map[string]any{"id": id}},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.ArchiveSavingsGoal.Errors, "failed to archive goal"); apiErr != nil {
		return nil, apiErr
	}
	if resp.ArchiveSavingsGoal.SavingsGoal == nil {
		return nil, errors.New(errors.APISchemaChanged, "goal archive response missing savingsGoal", errors.CatAPI, false, nil)
	}
	return toGoal(resp.ArchiveSavingsGoal.SavingsGoal), nil
}

func (s *Service) RestoreGoal(ctx context.Context, id string) (*Goal, error) {
	var resp struct {
		UnarchiveSavingsGoal struct {
			SavingsGoal *rawGoal       `json:"savingsGoal"`
			Errors      []payloadError `json:"errors"`
		} `json:"unarchiveSavingsGoal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_UnarchiveSavingsGoal",
		Query:         UnarchiveGoalMutation,
		Variables:     map[string]any{"input": map[string]any{"id": id}},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.UnarchiveSavingsGoal.Errors, "failed to restore goal"); apiErr != nil {
		return nil, apiErr
	}
	if resp.UnarchiveSavingsGoal.SavingsGoal == nil {
		return nil, errors.New(errors.APISchemaChanged, "goal restore response missing savingsGoal", errors.CatAPI, false, nil)
	}
	return toGoal(resp.UnarchiveSavingsGoal.SavingsGoal), nil
}

func (s *Service) UpdateGoalPriorities(ctx context.Context, ids []string) error {
	goals := make([]map[string]any, len(ids))
	for i, id := range ids {
		goals[i] = map[string]any{"id": id, "priority": i}
	}
	var resp struct {
		UpdateSavingsGoalsPriorities struct {
			Errors []payloadError `json:"errors"`
		} `json:"updateSavingsGoalsPriorities"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_UpdateSavingsGoalsPriorities",
		Query:         UpdateGoalPrioritiesMutation,
		Variables:     map[string]any{"input": map[string]any{"goals": goals}},
	}, &resp)
	if err != nil {
		return err
	}
	if apiErr := payloadErrorsToError(resp.UpdateSavingsGoalsPriorities.Errors, "failed to update goal priorities"); apiErr != nil {
		return apiErr
	}
	return nil
}

func (s *Service) setGoalAccountContribution(ctx context.Context, goalID, accountID string, amount *float64, useEntireBalance bool) (*Goal, error) {
	contributed := map[string]any{
		"goalId":                      goalID,
		"overrideInitialContribution": true,
		"useEntireBalance":            useEntireBalance,
	}
	if amount != nil {
		contributed["contributionAmount"] = *amount
	}
	var resp struct {
		CreateGoalAccountInitialContributions struct {
			Errors []payloadError `json:"errors"`
		} `json:"createGoalAccountInitialContributions"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_CreateSavingsGoalAccountInitialContributions",
		Query:         LinkGoalAccountMutation,
		Variables: map[string]any{
			"input": map[string]any{
				"accountId":        accountID,
				"contributedGoals": []any{contributed},
			},
		},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if apiErr := payloadErrorsToError(resp.CreateGoalAccountInitialContributions.Errors, "failed to link goal account"); apiErr != nil {
		return nil, apiErr
	}
	return s.GetGoal(ctx, goalID)
}

func (s *Service) LinkGoalAccount(ctx context.Context, goalID, accountID string, amount *float64, useEntireBalance bool) (*Goal, error) {
	return s.setGoalAccountContribution(ctx, goalID, accountID, amount, useEntireBalance)
}

func (s *Service) UnlinkGoalAccount(ctx context.Context, goalID, accountID string) (*Goal, error) {
	return s.setGoalAccountContribution(ctx, goalID, accountID, nil, false)
}
