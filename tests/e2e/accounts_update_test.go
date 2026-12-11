package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountVisibilityUpdate(t *testing.T) {
	requests := make(chan map[string]any, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OperationName string `json:"operationName"`
			Variables     struct {
				Input map[string]any `json:"input"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OperationName != "Common_UpdateAccount" {
			t.Errorf("unexpected account update request: %+v (%v)", req, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- req.Variables.Input
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"updateAccount":{"account":{"id":"acc-old","hideFromList":true,"hideTransactionsFromReports":true,"includeInNetWorth":false,"includeBalanceInNetWorth":false},"errors":null}}}`)
	}))
	defer server.Close()

	home, bin := authenticatedHome(t), buildBinary(t)
	env := []string{"MONARCH_API_ENDPOINT=" + server.URL}
	args := []string{"accounts", "update", "acc-old", "--hide-from-list", "--hide-transactions-from-reports", "--include-in-net-worth=false", "--json"}
	stdout, code := runWithHome(t, bin, home, env, append(args, "--dry-run")...)
	requireZero(t, code, stdout)
	var preview struct {
		Data struct {
			Mutations []struct {
				ResourceID string         `json:"resource_id"`
				After      map[string]any `json:"after"`
			} `json:"planned_mutations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &preview); err != nil || len(preview.Data.Mutations) != 1 {
		t.Fatalf("unexpected dry run: %s", stdout)
	}
	plan := preview.Data.Mutations[0]
	if plan.ResourceID != "acc-old" || plan.After["hideFromList"] != true || plan.After["hideTransactionsFromReports"] != true || plan.After["includeInNetWorth"] != false {
		t.Fatalf("unexpected visibility preview: %s", stdout)
	}
	select {
	case req := <-requests:
		t.Fatalf("dry run made a request: %+v", req)
	default:
	}

	stdout, code = runWithHome(t, bin, home, env, append(args, "--confirm")...)
	requireZero(t, code, stdout)
	select {
	case req := <-requests:
		if len(req) != 4 || req["id"] != "acc-old" || req["hideFromList"] != true || req["hideTransactionsFromReports"] != true || req["includeInNetWorth"] != false {
			t.Fatalf("unexpected remote update: %+v", req)
		}
	default:
		t.Fatal("expected an update request")
	}
	var result struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil || result.Data["hide_from_list"] != true || result.Data["hide_transactions_from_reports"] != true || result.Data["include_balance_in_net_worth"] != false {
		t.Fatalf("unexpected response: %s", stdout)
	}
}
