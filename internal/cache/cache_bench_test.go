package cache

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func BenchmarkSearchTransactions(b *testing.B) {
	dir := b.TempDir()
	store, err := NewStore(filepath.Join(dir, "bench.sqlite"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	if err := store.SaveTransactions(benchmarkTransactions(1000)); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := store.SearchTransactions("Merchant 7")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetStats(b *testing.B) {
	dir := b.TempDir()
	store, err := NewStore(filepath.Join(dir, "bench.sqlite"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	if err := store.SaveTransactions(benchmarkTransactions(100)); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := store.GetStats()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSaveTransactions(b *testing.B) {
	dir := b.TempDir()
	store, err := NewStore(filepath.Join(dir, "bench.sqlite"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	txs := benchmarkTransactions(1000)
	b.ResetTimer()
	for b.Loop() {
		if err := store.SaveTransactions(txs); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTransactions(b *testing.B) {
	dir := b.TempDir()
	store, err := NewStore(filepath.Join(dir, "bench.sqlite"))
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	if err := store.SaveTransactions(benchmarkTransactions(1000)); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for b.Loop() {
		_, err := store.Transactions()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkTransactions(count int) []Transaction {
	txs := make([]Transaction, count)
	for i := range txs {
		id := strconv.Itoa(i)
		txs[i] = Transaction{
			ID:       "tx_" + id,
			Date:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Hour),
			Merchant: "Merchant " + id,
			Category: "Category",
			Amount:   float64(i),
			Notes:    "some notes for transaction",
			Tags:     []Tag{{ID: "tag_" + id, Name: "tag " + id}},
			Splits:   []Split{{ID: "split_" + id, Amount: float64(i), Category: "Category", Merchant: "Merchant " + id}},
		}
	}
	return txs
}
