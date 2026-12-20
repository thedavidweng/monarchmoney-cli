package monarch

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"testing"
)

func TestFastCSVWriterMatchesStdlib(t *testing.T) {
	fields := []string{
		"",
		"plain",
		"contains,comma",
		`contains"quote`,
		"contains\r carriage return",
		"contains\nnewline",
		"contains\r\nboth",
		" leading space",
		"\tleading tab",
		"\vleading vertical tab",
		"\fleading form feed",
		"\u00a0leading unicode space",
		`\.`,
		"Café 😀",
		"line one\nline two, with \"quotes\"",
	}
	for _, field := range fields {
		t.Run(fmt.Sprintf("field_%d", len(field)), func(t *testing.T) {
			var want bytes.Buffer
			std := csv.NewWriter(&want)
			if err := std.Write([]string{field}); err != nil {
				t.Fatal(err)
			}
			std.Flush()

			var got bytes.Buffer
			fast := newFastCSVWriter(&got)
			if err := fast.Write([]string{field}); err != nil {
				t.Fatal(err)
			}
			fast.Flush()
			if err := fast.Error(); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatalf("output = %q, want %q", got.Bytes(), want.Bytes())
			}
		})
	}
}

func exportBenchmarkTransactions() []Transaction {
	txs := make([]Transaction, 1000)
	for i := range txs {
		txs[i] = Transaction{
			Date:                    "2026-05-08",
			ID:                      fmt.Sprintf("tx_%d", i),
			AccountID:               "acc_1",
			Merchant:                "Benchmark Merchant",
			PlaidName:               "BENCHMARK MERCHANT",
			DataProviderDescription: "Benchmark merchant purchase",
			Category:                "Food",
			CategoryGroup:           TransactionCategoryGroup{Name: "Food & Dining", Type: "expense"},
			Amount:                  -123.45,
			Notes:                   "benchmark notes",
			Tags:                    []Tag{{Name: "groceries"}, {Name: "essential"}},
			Goal:                    TransactionGoal{Name: "Vacation"},
			ReviewStatus:            "reviewed",
			Splits: []TransactionSplit{
				{Merchant: "Split Merchant", Category: "Food", Amount: -73.45, Notes: "first split"},
				{Merchant: "Split Merchant", Category: "Household", Amount: -50, Notes: "second split"},
			},
		}
	}
	return txs
}

func BenchmarkExportTransactionsCSV(b *testing.B) {
	txs := exportBenchmarkTransactions()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ExportTransactionsCSV(txs, io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}
