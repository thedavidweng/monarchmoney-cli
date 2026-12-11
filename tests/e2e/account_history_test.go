package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestAccountHistoryScopesSnapshotsAndFiltersDates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string `json:"query"`
			Variables struct {
				ID string `json:"id"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(req.Query, "aggregateSnapshots"):
			fmt.Fprint(w, `{"data":{"aggregateSnapshots":[{"date":"2026-05-02","balance":1000}]}}`)
		case !strings.Contains(req.Query, "snapshotsForAccount(accountId: $id)"):
			t.Errorf("expected snapshots scoped by account ID")
			w.WriteHeader(http.StatusBadRequest)
		case req.Variables.ID == "account-a":
			fmt.Fprint(w, `{"data":{"account":{"id":"account-a"},"snapshots":[{"date":"2026-05-01","signedBalance":10},{"date":"2026-05-02","signedBalance":20},{"date":"2026-05-03","signedBalance":30},{"date":"2026-05-04","signedBalance":40}]}}`)
		case req.Variables.ID == "account-b":
			fmt.Fprint(w, `{"data":{"account":{"id":"account-b"},"snapshots":[{"date":"2026-05-02","signedBalance":-80}]}}`)
		default:
			fmt.Fprint(w, `{"data":null,"errors":[{"message":"Not found","path":["snapshots"]}]}`)
		}
	}))
	defer server.Close()

	type snapshot struct {
		Date   string  `json:"date"`
		Amount float64 `json:"amount"`
	}
	bin := buildBinary(t)
	home := authenticatedHome(t)
	env := []string{"MONARCH_API_ENDPOINT=" + server.URL}
	for _, tc := range []struct {
		account string
		want    []snapshot
	}{
		{"account-a", []snapshot{{"2026-05-02", 20}, {"2026-05-03", 30}}},
		{"account-b", []snapshot{{"2026-05-02", -80}}},
	} {
		t.Run(tc.account, func(t *testing.T) {
			out, code := runWithHome(t, bin, home, env, "accounts", "history", tc.account, "--from", "2026-05-02", "--to", "2026-05-03", "--json")
			requireZero(t, code, out)
			assertValidEnvelope(t, out, "accounts.history")
			var envelope struct {
				Data []snapshot `json:"data"`
				Meta struct {
					Warnings []string `json:"warnings"`
				} `json:"meta"`
			}
			if err := json.Unmarshal([]byte(out), &envelope); err != nil {
				t.Fatalf("decode result: %v", err)
			}
			if !slices.Equal(envelope.Data, tc.want) {
				t.Errorf("snapshots = %v, want %v", envelope.Data, tc.want)
			}
			if len(envelope.Meta.Warnings) != 0 {
				t.Errorf("unexpected history warning: %v", envelope.Meta.Warnings)
			}
		})
	}
	out, code := runWithHome(t, bin, home, env, "accounts", "history", "missing", "--json")
	if code != 1 || !strings.Contains(out, "RESOURCE_NOT_FOUND") {
		t.Errorf("missing account returned exit %d: %s", code, out)
	}
}
