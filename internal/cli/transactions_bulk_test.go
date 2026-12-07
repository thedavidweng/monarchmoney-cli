package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thedavidweng/monarchmoney-cli/internal/testutil"
)

func TestTransactionsBulkCategorizeParallelDeterministicErrors(t *testing.T) {
	dir := t.TempDir()
	exitCode := withCacheCommandTestDefaults(t, filepath.Join(dir, "session.json"), filepath.Join(dir, "cache.sqlite"))
	saveTestSession(t, filepath.Join(dir, "session.json"))
	t.Setenv("XDG_STATE_HOME", dir)

	oldIDs, oldCategory, oldReviewed := bulkTxIDs, bulkCategoryID, bulkMarkReviewed
	oldDryRun, oldConfirm, oldReadOnly := dryRun, confirm, readOnly
	bulkTxIDs = []string{"tx1", "tx2", "tx3", "tx4", "tx5", "tx6", "tx7", "tx8"}
	bulkCategoryID = "cat_food"
	bulkMarkReviewed = true
	dryRun = false
	confirm = true
	readOnly = false
	transactionsBulkCategorizeCmd.SetContext(context.Background())
	t.Cleanup(func() {
		bulkTxIDs, bulkCategoryID, bulkMarkReviewed = oldIDs, oldCategory, oldReviewed
		dryRun, confirm, readOnly = oldDryRun, oldConfirm, oldReadOnly
	})

	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	http.DefaultTransport = testutil.RoundTripFunc(func(req *http.Request) (*http.Response, error) {
		var gqlReq struct {
			OperationName string `json:"operationName"`
			Variables     struct {
				Input struct {
					ID string `json:"id"`
				} `json:"input"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(req.Body).Decode(&gqlReq); err != nil {
			return nil, err
		}
		if gqlReq.OperationName != "Web_TransactionDrawerUpdateTransaction" {
			return nil, fmt.Errorf("unexpected operation %q", gqlReq.OperationName)
		}

		current := inFlight.Add(1)
		for {
			max := maxInFlight.Load()
			if current <= max || maxInFlight.CompareAndSwap(max, current) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		inFlight.Add(-1)

		id := gqlReq.Variables.Input.ID
		if id == "tx2" || id == "tx5" || id == "tx7" {
			return testutil.JSONResponse(fmt.Sprintf(`{"errors":[{"message":"boom-%s"}]}`, id)), nil
		}
		return testutil.JSONResponse(fmt.Sprintf(`{"data":{"updateTransaction":{"transaction":{"id":%q,"amount":0,"date":"2026-01-01","notes":"","hideFromReports":false,"needsReview":false,"category":{"name":"Food"},"merchant":{"name":"Merchant"}}}}}`, id)), nil
	})

	out := captureStdout(t, func() {
		transactionsBulkCategorizeCmd.Run(transactionsBulkCategorizeCmd, nil)
	})

	if *exitCode != 0 {
		t.Fatalf("exitCode = %d; output=%q", *exitCode, out)
	}
	if got := maxInFlight.Load(); got != 4 {
		t.Fatalf("max in-flight mutations = %d, want bounded concurrency of 4", got)
	}

	var env struct {
		OK   bool `json:"ok"`
		Data struct {
			Total      int      `json:"total"`
			Successful int      `json:"successful"`
			Failed     int      `json:"failed"`
			Errors     []string `json:"errors"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("stdout is not readable JSON: %v\n%s", err, out)
	}
	wantErrors := []string{"tx2: [API_ERROR] boom-tx2", "tx5: [API_ERROR] boom-tx5", "tx7: [API_ERROR] boom-tx7"}
	if !env.OK || env.Data.Total != 8 || env.Data.Successful != 5 || env.Data.Failed != 3 || strings.Join(env.Data.Errors, "|") != strings.Join(wantErrors, "|") {
		t.Fatalf("unexpected envelope: %s", out)
	}
}
