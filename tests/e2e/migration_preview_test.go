package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
)

func TestAccountMigrationPreviews(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OperationName string            `json:"operationName"`
			Variables     map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OperationName != "AccountDetails_getAccount" {
			t.Errorf("unexpected verification request: %+v, error: %v", req, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id := req.Variables["id"]
		mu.Lock()
		requests = append(requests, id)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if id == "acc-1" {
			fmt.Fprint(w, `{"data":{"account":{"id":"acc-1","displayName":"Savings"}}}`)
			return
		}
		fmt.Fprint(w, `{"data":{"account":null}}`)
	}))
	defer server.Close()

	home := authenticatedHome(t)
	offlineHome := t.TempDir()
	env := []string{"MONARCH_API_ENDPOINT=" + server.URL}
	bin := buildBinary(t)
	dir := t.TempDir()
	csv := filepath.Join(dir, "history.csv")
	if err := os.WriteFile(csv, []byte("Date,Amount,Account Name\n2026-01-01,100,Savings\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	badCSV := filepath.Join(dir, "invalid.csv")
	if err := os.WriteFile(badCSV, []byte("Date,Amount\n2026-01-01,\"unfinished\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		args      []string
		verified  bool
		errorCode string
	}{
		{name: "offline delete", args: []string{"delete", "acc-1"}},
		{name: "verified delete", args: []string{"delete", "acc-1", "--verify-account"}, verified: true},
		{name: "missing account", args: []string{"delete", "missing", "--verify-account"}, errorCode: "RESOURCE_NOT_FOUND"},
		{name: "missing file", args: []string{"upload-history", "acc-1", filepath.Join(dir, "missing.csv")}, errorCode: "INVALID_ARGUMENTS"},
		{name: "malformed CSV", args: []string{"upload-history", "acc-1", badCSV}, errorCode: "INVALID_ARGUMENTS"},
		{name: "offline upload", args: []string{"upload-history", "acc-1", csv}},
		{name: "verified upload", args: []string{"upload-history", "acc-1", csv, "--verify-account"}, verified: true},
		{name: "upload to missing account", args: []string{"upload-history", "missing", csv, "--verify-account"}, errorCode: "RESOURCE_NOT_FOUND"},
		{name: "verification without dry run", args: []string{"delete", "acc-1", "--verify-account", "--dry-run=false", "--confirm"}, errorCode: "INVALID_ARGUMENTS"},
		{name: "read-only verified preview", args: []string{"delete", "acc-1", "--verify-account", "--read-only"}, errorCode: "READ_ONLY_VIOLATION"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"accounts", "--dry-run", "--json"}, tc.args...)
			testHome := offlineHome
			if slices.Contains(tc.args, "--verify-account") {
				testHome = home
			}
			stdout, code := runWithHome(t, bin, testHome, env, args...)
			var result struct {
				Data struct {
					Mutations []struct {
						Before struct {
							Verified *bool  `json:"account_verified"`
							Name     string `json:"account_name"`
						} `json:"before"`
					} `json:"planned_mutations"`
				} `json:"data"`
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal([]byte(stdout), &result); err != nil {
				t.Fatalf("decode response: %v: %s", err, stdout)
			}
			if tc.errorCode != "" {
				if code == 0 || result.Error.Code != tc.errorCode {
					t.Fatalf("expected %s, got exit %d: %s", tc.errorCode, code, stdout)
				}
				return
			}
			requireZero(t, code, stdout)
			mutations := result.Data.Mutations
			if len(mutations) != 1 || mutations[0].Before.Verified == nil || *mutations[0].Before.Verified != tc.verified || tc.verified && mutations[0].Before.Name != "Savings" {
				t.Fatalf("unexpected verification preview: %s", stdout)
			}
		})
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"acc-1", "missing", "acc-1", "missing"}; !slices.Equal(requests, want) {
		t.Fatalf("account lookups = %v, want %v", requests, want)
	}
}

func TestConfirmedInvalidBalanceUploadIsAudited(t *testing.T) {
	home := authenticatedHome(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid balance upload made a remote request")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	stdout, code := runWithHome(t, buildBinary(t), home, []string{"MONARCH_API_ENDPOINT=" + server.URL}, "accounts", "upload-history", "acc-1", filepath.Join(home, "missing.csv"), "--confirm", "--json")
	if code != 2 {
		t.Fatalf("expected invalid arguments, got exit %d: %s", code, stdout)
	}
	logs, err := filepath.Glob(filepath.Join(home, "*monarchmoney-cli", "audit", "*.jsonl"))
	if err != nil || len(logs) != 1 {
		t.Fatalf("expected one audit log, got %v: %v", logs, err)
	}
	body, err := os.ReadFile(logs[0])
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Command    string `json:"command"`
		ResourceID string `json:"resource_id"`
		Confirmed  bool   `json:"confirmed"`
		Result     string `json:"result"`
		ErrorCode  string `json:"error_code"`
	}
	if err := json.Unmarshal(body, &record); err != nil || record.Command != "accounts.upload-history" || record.ResourceID != "acc-1" || !record.Confirmed || record.Result != "failure" || record.ErrorCode != "INVALID_ARGUMENTS" {
		t.Fatalf("unexpected audit record: %s (%v)", body, err)
	}
}

func TestTransactionCreatePreviewIncludesWriteDetails(t *testing.T) {
	stdout, code := run(t, buildBinary(t), "transactions", "create", "--amount", "20", "--date", "2026-01-01", "--merchant", "Store", "--category", "food", "--account", "acc-1", "--notes", "Receipt copied", "--dry-run", "--json")
	requireZero(t, code, stdout)
	var plan struct {
		Data struct {
			Mutations []struct {
				After map[string]any `json:"after"`
			} `json:"planned_mutations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &plan); err != nil || len(plan.Data.Mutations) != 1 {
		t.Fatalf("decode preview: %v: %s", err, stdout)
	}
	after := plan.Data.Mutations[0].After
	if after["accountId"] != "acc-1" || after["notes"] != "Receipt copied" {
		t.Fatalf("preview does not identify the account and notes: %s", stdout)
	}
}
