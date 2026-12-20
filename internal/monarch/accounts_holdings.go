package monarch

import (
	"context"

	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var GetAccountHoldingsQuery = queries.Get("accounts/holdings.graphql")

type Holding struct {
	ID         string  `json:"id"`
	Quantity   float64 `json:"quantity"`
	Basis      float64 `json:"basis"`
	TotalValue float64 `json:"total_value"`
}

func (s *Service) GetAccountHoldings(ctx context.Context, accountID string) ([]Holding, error) {
	var resp struct {
		Portfolio struct {
			AggregateHoldings struct {
				Edges []struct {
					Node struct {
						ID         string  `json:"id"`
						Quantity   float64 `json:"quantity"`
						Basis      float64 `json:"basis"`
						TotalValue float64 `json:"totalValue"`
						Holdings   []struct {
							ID       string  `json:"id"`
							Quantity float64 `json:"quantity"`
							Name     string  `json:"name"`
							Ticker   string  `json:"ticker"`
							Account  struct {
								ID string `json:"id"`
							} `json:"account"`
						} `json:"holdings"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"aggregateHoldings"`
		} `json:"portfolio"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Web_GetHoldings",
		Query:         GetAccountHoldingsQuery,
	}, &resp)
	if err != nil {
		return nil, err
	}

	var holdings []Holding
	for _, edge := range resp.Portfolio.AggregateHoldings.Edges {
		if accountID != "" {
			matched := false
			for _, h := range edge.Node.Holdings {
				if h.Account.ID == accountID {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		node := edge.Node
		holdings = append(holdings, Holding{
			ID:         node.ID,
			Quantity:   node.Quantity,
			Basis:      node.Basis,
			TotalValue: node.TotalValue,
		})
	}

	return holdings, nil
}

type SecurityHolding struct {
	ID        string  `json:"id"`
	Ticker    string  `json:"ticker"`
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	Basis     float64 `json:"basis"`
	Value     float64 `json:"value"`
	AccountID string  `json:"account_id"`
}

func (s *Service) ListHoldings(ctx context.Context) ([]SecurityHolding, error) {
	var resp struct {
		Portfolio struct {
			AggregateHoldings struct {
				Edges []struct {
					Node struct {
						Holdings []struct {
							ID        string  `json:"id"`
							Quantity  float64 `json:"quantity"`
							Name      string  `json:"name"`
							Ticker    string  `json:"ticker"`
							Value     float64 `json:"value"`
							CostBasis float64 `json:"costBasis"`
							Account   struct {
								ID string `json:"id"`
							} `json:"account"`
						} `json:"holdings"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"aggregateHoldings"`
		} `json:"portfolio"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Web_GetHoldings",
		Query:         GetAccountHoldingsQuery,
	}, &resp)
	if err != nil {
		return nil, err
	}

	var holdings []SecurityHolding
	for _, edge := range resp.Portfolio.AggregateHoldings.Edges {
		for _, h := range edge.Node.Holdings {
			holdings = append(holdings, SecurityHolding{
				ID:        h.ID,
				Ticker:    h.Ticker,
				Name:      h.Name,
				Quantity:  h.Quantity,
				Basis:     h.CostBasis,
				Value:     h.Value,
				AccountID: h.Account.ID,
			})
		}
	}
	return holdings, nil
}
