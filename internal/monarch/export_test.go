package monarch

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"
)

func TestExportTransactionsCSVEscapingMultilingualEmptyAndLarge(t *testing.T) {
	txs := []Transaction{{
		Date: "2026-05-08", ID: "tx_unicode", AccountID: "acc_1", Merchant: "Café, quoted \"merchant\"",
		PlaidName: "CAFÉ ", Category: "Food", Amount: -20.5, Notes: "línea uno\nlínea dos 😀",
	}}
	var buf bytes.Buffer
	if err := ExportTransactionsCSV(txs, &buf); err != nil {
		t.Fatalf("ExportTransactionsCSV() error = %v", err)
	}
	rows, err := csv.NewReader(bytes.NewReader(buf.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("exported CSV does not parse: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want header plus one row", len(rows))
	}
	if rows[1][3] != txs[0].Merchant || rows[1][4] != txs[0].PlaidName || rows[1][10] != txs[0].Notes {
		t.Fatalf("escaped multilingual row = %#v", rows[1])
	}

	buf.Reset()
	if err := ExportTransactionsCSV(nil, &buf); err != nil {
		t.Fatalf("ExportTransactionsCSV(empty) error = %v", err)
	}
	rows, err = csv.NewReader(bytes.NewReader(buf.Bytes())).ReadAll()
	if err != nil || len(rows) != 1 {
		t.Fatalf("empty rows = %d, err = %v; want header only", len(rows), err)
	}

	buf.Reset()
	large := make([]Transaction, 2000)
	for i := range large {
		large[i] = Transaction{Date: "2026-05-08", ID: fmt.Sprintf("tx_%d", i), AccountID: "acc_1", Merchant: "Repetitive Merchant", Category: "Food", Amount: -1.23}
	}
	if err := ExportTransactionsCSV(large, &buf); err != nil {
		t.Fatalf("ExportTransactionsCSV(large) error = %v", err)
	}
	if got := strings.Count(buf.String(), "Repetitive Merchant"); got != len(large) {
		t.Fatalf("large export merchant rows = %d, want %d", got, len(large))
	}
}
