package monarch

import (
	"context"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var (
	ListGoalEventsQuery      = queries.Get("goals/events.graphql")
	ContributeToGoalMutation = queries.Get("goals/contribute.graphql")
	WithdrawFromGoalMutation = queries.Get("goals/withdraw.graphql")
	UpdateGoalEventMutation  = queries.Get("goals/event_update.graphql")
	DeleteGoalEventMutation  = queries.Get("goals/event_delete.graphql")
)

type GoalEvent struct {
	ID          string  `json:"id"`
	Date        string  `json:"date,omitempty"`
	Amount      float64 `json:"amount"`
	Type        string  `json:"type,omitempty"`
	Notes       string  `json:"notes,omitempty"`
	GoalID      string  `json:"goal_id,omitempty"`
	GoalName    string  `json:"goal_name,omitempty"`
	AccountID   string  `json:"account_id,omitempty"`
	AccountName string  `json:"account_name,omitempty"`
}

type rawGoalEvent struct {
	ID     string  `json:"id"`
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
	Type   string  `json:"type"`
	Notes  string  `json:"notes"`
	Goal   *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"goal"`
	Account *struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	} `json:"account"`
}

func toGoalEvent(r *rawGoalEvent) *GoalEvent {
	e := &GoalEvent{ID: r.ID, Date: r.Date, Amount: r.Amount, Type: r.Type, Notes: r.Notes}
	if r.Goal != nil {
		e.GoalID, e.GoalName = r.Goal.ID, r.Goal.Name
	}
	if r.Account != nil {
		e.AccountID, e.AccountName = r.Account.ID, r.Account.DisplayName
	}
	return e
}

func (s *Service) ListGoalEvents(ctx context.Context, goalID string) ([]*GoalEvent, error) {
	var resp struct {
		SavingsGoal *struct {
			GoalEvents []*rawGoalEvent `json:"goalEvents"`
		} `json:"savingsGoal"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Common_SavingsGoalEvents",
		Query:         ListGoalEventsQuery,
		Variables:     map[string]any{"id": goalID},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.SavingsGoal == nil {
		return []*GoalEvent{}, nil
	}
	out := make([]*GoalEvent, 0, len(resp.SavingsGoal.GoalEvents))
	for _, r := range resp.SavingsGoal.GoalEvents {
		if r != nil {
			out = append(out, toGoalEvent(r))
		}
	}
	return out, nil
}

func (s *Service) createGoalEvent(ctx context.Context, operation, query, goalID, accountID string, amount float64, date, notes *string) (*GoalEvent, error) {
	input := map[string]any{
		"id": goalID, "accountId": accountID, "amount": amount,
	}
	if date != nil {
		input["date"] = *date
	}
	if notes != nil {
		input["notes"] = *notes
	}
	var raw struct {
		CreateSavingsGoalContribution *struct {
			GoalEvent *rawGoalEvent `json:"goalEvent"`
		} `json:"createSavingsGoalContribution"`
		CreateSavingsGoalWithdrawal *struct {
			GoalEvent *rawGoalEvent `json:"goalEvent"`
		} `json:"createSavingsGoalWithdrawal"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: operation,
		Query:         query,
		Variables:     map[string]any{"input": input},
	}, &raw)
	if err != nil {
		return nil, err
	}
	var created *rawGoalEvent
	if raw.CreateSavingsGoalContribution != nil {
		created = raw.CreateSavingsGoalContribution.GoalEvent
	}
	if raw.CreateSavingsGoalWithdrawal != nil {
		created = raw.CreateSavingsGoalWithdrawal.GoalEvent
	}
	if created == nil || created.ID == "" {
		return nil, errors.New(errors.APISchemaChanged, "goal event creation response missing goalEvent", errors.CatAPI, false, nil)
	}
	events, err := s.ListGoalEvents(ctx, goalID)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		if e.ID == created.ID {
			return e, nil
		}
	}
	return nil, errors.New(errors.APISchemaChanged, "goal event was created but could not be refetched", errors.CatAPI, false, nil)
}

func (s *Service) ContributeToGoal(ctx context.Context, goalID, accountID string, amount float64, date, notes *string) (*GoalEvent, error) {
	return s.createGoalEvent(ctx, "Common_ContributeToSavingsGoal", ContributeToGoalMutation, goalID, accountID, amount, date, notes)
}

func (s *Service) WithdrawFromGoal(ctx context.Context, goalID, accountID string, amount float64, date, notes *string) (*GoalEvent, error) {
	return s.createGoalEvent(ctx, "Common_WithdrawFromSavingsGoal", WithdrawFromGoalMutation, goalID, accountID, amount, date, notes)
}

func (s *Service) UpdateGoalEvent(ctx context.Context, eventID string, date, notes *string) (*GoalEvent, error) {
	input := map[string]any{"eventId": eventID}
	if date != nil {
		input["date"] = *date
	}
	if notes != nil {
		input["notes"] = *notes
	}
	var resp struct {
		UpdateGoalEvent struct {
			GoalEvent *rawGoalEvent `json:"goalEvent"`
		} `json:"updateGoalEvent"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_UpdateSavingsGoalEvent",
		Query:         UpdateGoalEventMutation,
		Variables:     map[string]any{"input": input},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.UpdateGoalEvent.GoalEvent == nil {
		return nil, errors.New(errors.APISchemaChanged, "goal event update response missing goalEvent", errors.CatAPI, false, nil)
	}
	return toGoalEvent(resp.UpdateGoalEvent.GoalEvent), nil
}

func (s *Service) DeleteGoalEvent(ctx context.Context, eventID string) error {
	var resp struct {
		DeleteGoalEvent struct {
			Success bool `json:"success"`
		} `json:"deleteGoalEvent"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_DeleteSavingsGoalEvent",
		Query:         DeleteGoalEventMutation,
		Variables:     map[string]any{"input": map[string]any{"eventId": eventID}},
	}, &resp)
	if err != nil {
		return err
	}
	if !resp.DeleteGoalEvent.Success {
		return errors.New(errors.APIError, "failed to delete goal event", errors.CatAPI, false, nil)
	}
	return nil
}
