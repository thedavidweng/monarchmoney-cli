package monarch

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
)

func transactionPagePayload(offset, count, total int) string {
	results := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		results = append(results, map[string]any{
			"id":        fmt.Sprintf("tx-%d", offset+i),
			"date":      "2026-05-08",
			"amount":    -20.0,
			"plaidName": "plaid",
			"merchant":  map[string]any{"name": "Store"},
			"account":   map[string]any{"id": "acc-1", "displayName": "Checking"},
		})
	}
	payload, _ := json.Marshal(map[string]any{
		"allTransactions": map[string]any{
			"results":    results,
			"totalCount": total,
		},
	})
	return string(payload)
}

func TestListAllTransactionsMultiPage(t *testing.T) {
	t.Run("fetches all pages in parallel and preserves order", func(t *testing.T) {
		const total = 2500
		var mu sync.Mutex
		offsetsSeen := map[int]bool{}
		var inFlight, maxInFlight atomic.Int32
		var arrived atomic.Int32
		release := make(chan struct{})

		var client *mockClient
		client = &mockClient{
			token: "token",
			handler: func(req *graphql.Request, result any) error {
				vars := req.Variables
				offset, _ := vars["offset"].(int)
				limit, _ := vars["limit"].(int)

				cur := inFlight.Add(1)
				for {
					prev := maxInFlight.Load()
					if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
						break
					}
				}
				defer inFlight.Add(-1)

				// Hold later pages until both have started so the overlap check
				// does not depend on the scheduler finishing one request first.
				if offset != 0 {
					if arrived.Add(1) == 2 {
						close(release)
					}
					select {
					case <-release:
					case <-time.After(2 * time.Second):
					}
				}

				mu.Lock()
				if offsetsSeen[offset] {
					t.Errorf("duplicate fetch for offset %d", offset)
				}
				offsetsSeen[offset] = true
				mu.Unlock()

				count := limit
				if offset+count > total {
					count = total - offset
				}
				return client.respond(result, transactionPagePayload(offset, count, total))
			},
		}

		got, err := NewService(client).ListAllTransactions(context.Background(), &ListTransactionsOptions{})
		if err != nil {
			t.Fatalf("ListAllTransactions: %v", err)
		}
		if len(got) != total {
			t.Fatalf("got %d transactions, want %d", len(got), total)
		}
		for i := range got {
			want := fmt.Sprintf("tx-%d", i)
			if got[i].ID != want {
				t.Fatalf("got[%d].ID = %q, want %q", i, got[i].ID, want)
			}
		}
		if len(offsetsSeen) != 3 {
			t.Fatalf("expected 3 page fetches (0, 1000, 2000), got %d: %v", len(offsetsSeen), offsetsSeen)
		}
		if maxInFlight.Load() < 2 {
			t.Fatalf("expected parallel page fetches, max in-flight was %d", maxInFlight.Load())
		}
	})

	t.Run("single page result does not fetch more", func(t *testing.T) {
		var calls atomic.Int32
		var client *mockClient
		client = &mockClient{
			token: "token",
			handler: func(req *graphql.Request, result any) error {
				calls.Add(1)
				return client.respond(result, transactionPagePayload(0, 5, 5))
			},
		}
		got, err := NewService(client).ListAllTransactions(context.Background(), &ListTransactionsOptions{})
		if err != nil {
			t.Fatalf("ListAllTransactions: %v", err)
		}
		if len(got) != 5 {
			t.Fatalf("got %d transactions, want 5", len(got))
		}
		if calls.Load() != 1 {
			t.Fatalf("expected 1 fetch, got %d", calls.Load())
		}
	})

	t.Run("page fetch failure propagates", func(t *testing.T) {
		var client *mockClient
		client = &mockClient{
			token: "token",
			handler: func(req *graphql.Request, result any) error {
				offset, _ := req.Variables["offset"].(int)
				if offset == 1000 {
					return fmt.Errorf("page failed")
				}
				return client.respond(result, transactionPagePayload(offset, 1000, 3000))
			},
		}
		if _, err := NewService(client).ListAllTransactions(context.Background(), &ListTransactionsOptions{}); err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestGetDuplicateTransactionsMultiPage(t *testing.T) {
	txJSON := func(id, date string, amount float64, plaid, account string) map[string]any {
		return map[string]any{
			"id":        id,
			"date":      date,
			"amount":    amount,
			"plaidName": plaid,
			"merchant":  map[string]any{"name": "Store"},
			"account":   map[string]any{"id": account, "displayName": "Checking"},
		}
	}

	t.Run("detects duplicates across pages", func(t *testing.T) {
		// Page 1 (offset 0) has 2 transactions, page 2 (offset 2) has a duplicate
		// of one of them, so totalCount forces a second page fetch.
		page0 := []map[string]any{
			txJSON("tx-1", "2026-05-08", -20.0, "plaid-a", "acc-1"),
			txJSON("tx-2", "2026-05-09", -30.0, "plaid-b", "acc-1"),
		}
		page1 := []map[string]any{
			txJSON("tx-3", "2026-05-08", -20.0, "plaid-a", "acc-1"),
		}

		var client *mockClient
		client = &mockClient{
			token: "token",
			handler: func(req *graphql.Request, result any) error {
				offset, _ := req.Variables["offset"].(int)
				var results []map[string]any
				switch offset {
				case 0:
					results = page0
				case 2:
					results = page1
				default:
					t.Fatalf("unexpected offset %d", offset)
				}
				payload, _ := json.Marshal(map[string]any{
					"allTransactions": map[string]any{
						"results":    results,
						"totalCount": 3,
					},
				})
				return client.respond(result, string(payload))
			},
		}

		got, err := NewService(client).GetDuplicateTransactions(context.Background(), "2026-05-01", "2026-05-31")
		if err != nil {
			t.Fatalf("GetDuplicateTransactions: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d duplicates, want 2 (tx-1 and tx-3)", len(got))
		}
		ids := map[string]bool{got[0].ID: true, got[1].ID: true}
		if !ids["tx-1"] || !ids["tx-3"] {
			t.Fatalf("expected tx-1 and tx-3 as duplicates, got %v", ids)
		}
	})

	t.Run("non-duplicates are excluded", func(t *testing.T) {
		page0 := []map[string]any{
			txJSON("tx-1", "2026-05-08", -20.0, "plaid-a", "acc-1"),
			txJSON("tx-2", "2026-05-08", -20.0, "plaid-a", "acc-2"),  // different account
			txJSON("tx-3", "2026-05-08", -20.01, "plaid-a", "acc-1"), // different amount
			txJSON("tx-4", "2026-05-09", -20.0, "plaid-a", "acc-1"),  // different date
		}
		var client *mockClient
		client = &mockClient{
			token: "token",
			handler: func(req *graphql.Request, result any) error {
				payload, _ := json.Marshal(map[string]any{
					"allTransactions": map[string]any{
						"results":    page0,
						"totalCount": len(page0),
					},
				})
				return client.respond(result, string(payload))
			},
		}
		got, err := NewService(client).GetDuplicateTransactions(context.Background(), "2026-05-01", "2026-05-31")
		if err != nil {
			t.Fatalf("GetDuplicateTransactions: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("got %d duplicates, want 0", len(got))
		}
	})
}
