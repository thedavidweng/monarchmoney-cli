package cli

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/thedavidweng/monarchmoney-cli/internal/testutil"
)

func withTransactionExportFlags(t *testing.T) {
	t.Helper()
	oldFormat, oldOutput, oldCompression := format, outputFile, exportCompression
	oldLimit, oldOffset := limit, offset
	format = "json"
	outputFile = ""
	exportCompression = "none"
	limit = 1000
	offset = 0
	transactionsExportCmd.SetContext(context.Background())
	t.Cleanup(func() {
		format, outputFile, exportCompression = oldFormat, oldOutput, oldCompression
		limit, offset = oldLimit, oldOffset
	})
}

func mockTransactionExportTransport(t *testing.T) {
	t.Helper()
	http.DefaultTransport = testutil.RoundTripFunc(func(req *http.Request) (*http.Response, error) {
		var gqlReq struct {
			OperationName string `json:"operationName"`
		}
		if err := json.NewDecoder(req.Body).Decode(&gqlReq); err != nil {
			t.Fatalf("Decode request error = %v", err)
		}
		if gqlReq.OperationName != "GetTransactionsList" {
			t.Fatalf("unexpected operation %q", gqlReq.OperationName)
		}
		return testutil.JSONResponse(`{"data":{"allTransactions":{"results":[{"id":"tx_1","date":"2026-05-09","amount":-12.34,"merchant":{"name":"Café"},"category":{"name":"Dining","group":{"name":"Food","type":"expense"}},"account":{"id":"acc_1"},"notes":"multilingual notes"}],"totalCount":1}}}`), nil
	})
}

func TestTransactionsExportGzipRoundTrip(t *testing.T) {
	dir := t.TempDir()
	exitCode := withCacheCommandTestDefaults(t, filepath.Join(dir, "session.json"), filepath.Join(dir, "cache.sqlite"))
	saveTestSession(t, filepath.Join(dir, "session.json"))
	withTransactionExportFlags(t)
	transactionsExportCmd.SetContext(context.Background())
	mockTransactionExportTransport(t)
	format = "csv"
	exportCompression = "gzip"
	outputFile = filepath.Join(dir, "transactions.csv")

	out := captureStdout(t, func() {
		transactionsExportCmd.Run(transactionsExportCmd, nil)
	})

	if *exitCode != 0 {
		t.Fatalf("exitCode = %d; output=%q", *exitCode, out)
	}
	if _, err := os.Stat(outputFile); !os.IsNotExist(err) {
		t.Fatalf("uncompressed export exists at input path: %v", err)
	}
	compressed, err := os.ReadFile(outputFile + ".gz")
	if err != nil {
		t.Fatalf("gzip export missing: %v", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if err := zr.Close(); err != nil {
		t.Fatal(err)
	}
	text := string(plain)
	for _, want := range []string{"Date,ID,AccountID", "2026-05-09,tx_1,acc_1,Café", "multilingual notes"} {
		if !strings.Contains(text, want) {
			t.Fatalf("gzip CSV missing %q:\n%s", want, text)
		}
	}
}

func TestTransactionsExportJSONStdoutRemainsReadable(t *testing.T) {
	dir := t.TempDir()
	exitCode := withCacheCommandTestDefaults(t, filepath.Join(dir, "session.json"), filepath.Join(dir, "cache.sqlite"))
	saveTestSession(t, filepath.Join(dir, "session.json"))
	withTransactionExportFlags(t)
	transactionsExportCmd.SetContext(context.Background())
	mockTransactionExportTransport(t)

	out := captureStdout(t, func() {
		transactionsExportCmd.Run(transactionsExportCmd, nil)
	})

	if *exitCode != 0 {
		t.Fatalf("exitCode = %d; output=%q", *exitCode, out)
	}
	var env struct {
		OK   bool `json:"ok"`
		Data []struct {
			ID       string `json:"id"`
			Merchant string `json:"merchant"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("stdout is not readable JSON: %v\n%s", err, out)
	}
	if !env.OK || len(env.Data) != 1 || env.Data[0].ID != "tx_1" || env.Data[0].Merchant != "Café" {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestTransactionsExportCSVFileIsAtomicAndPrivate(t *testing.T) {
	dir := t.TempDir()
	exitCode := withCacheCommandTestDefaults(t, filepath.Join(dir, "session.json"), filepath.Join(dir, "cache.sqlite"))
	saveTestSession(t, filepath.Join(dir, "session.json"))
	withTransactionExportFlags(t)
	transactionsExportCmd.SetContext(context.Background())
	mockTransactionExportTransport(t)
	format = "csv"
	outputFile = filepath.Join(dir, "transactions.csv")

	out := captureStdout(t, func() {
		transactionsExportCmd.Run(transactionsExportCmd, nil)
	})

	if *exitCode != 0 {
		t.Fatalf("exitCode = %d; output=%q", *exitCode, out)
	}
	plain, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("CSV export missing: %v", err)
	}
	text := string(plain)
	for _, want := range []string{"Date,ID,AccountID", "2026-05-09,tx_1,acc_1,Café", "multilingual notes"} {
		if !strings.Contains(text, want) {
			t.Fatalf("CSV missing %q:\n%s", want, text)
		}
	}
	info, err := os.Stat(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o, want 600", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp-") {
			t.Fatalf("temporary export remains: %s", entry.Name())
		}
	}
}

func TestTransactionsExportRejectsGzipWithoutFile(t *testing.T) {
	dir := t.TempDir()
	exitCode := withCacheCommandTestDefaults(t, filepath.Join(dir, "session.json"), filepath.Join(dir, "cache.sqlite"))
	withTransactionExportFlags(t)
	format = "csv"
	exportCompression = "gzip"

	out := captureStdout(t, func() {
		transactionsExportCmd.Run(transactionsExportCmd, nil)
	})

	if *exitCode == 0 {
		t.Fatalf("exitCode = 0, want validation failure; output=%q", out)
	}
	if !strings.Contains(out, "--compression=gzip requires --format=csv and --output") {
		t.Fatalf("output = %q, want validation error", out)
	}
}
