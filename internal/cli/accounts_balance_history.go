package cli

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/monarch"
	"github.com/thedavidweng/monarchmoney-cli/internal/safety"
)

var accountsHistoryCmd = &cobra.Command{
	Use:   "history <account-id>",
	Short: "Get daily balance history for an account",
	Long:  "Get signed daily balances for one account. Use --from and --to to limit the dates inclusively.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "accounts.history", "failed to get history",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.HistoryRecord, error) {
				if err := validateOptionalDate("from", historyFrom); err != nil {
					return nil, err
				}
				if err := validateOptionalDate("to", historyTo); err != nil {
					return nil, err
				}
				return svc.GetAccountHistory(ctx, args[0], historyFrom, historyTo)
			},
			func(history []monarch.HistoryRecord) {
				fmt.Printf("%-12s %10s\n", "DATE", "AMOUNT")
				for _, r := range history {
					fmt.Printf("%-12s %10.2f\n", r.Date, r.Amount)
				}
			})
	},
}

var accountsUploadHistoryCmd = &cobra.Command{
	Use:   "upload-history <account-id> <file>",
	Short: "Upload balance history for an account (requires --confirm)",
	Long:  "Upload a balance history CSV. Use --dry-run --verify-account --json to check the file and look up the target without uploading.",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		id, path := args[0], args[1]
		runAccountMutation(cmd, "accounts.upload-history", "failed to upload history", safety.TierMutation, func() (mutation, *errors.Error) {
			if dryRun {
				file, err := openBalanceHistoryCSV(path)
				if err != nil {
					return mutation{}, err
				}
				file.Close()
			}
			return mutation{
				resourceID: id,
				planAfter:  map[string]string{"file": path},
				do: func(ctx context.Context, svc *monarch.Service) (any, error) {
					file, err := openBalanceHistoryCSV(path)
					if err != nil {
						return nil, err
					}
					defer file.Close()
					if err := svc.UploadAccountBalanceHistory(ctx, id, file); err != nil {
						return nil, err
					}
					return map[string]string{"status": "uploaded"}, nil
				},
				human: func() { fmt.Printf("Successfully uploaded history for account %s.\n", id) },
			}, nil
		})
	},
}

func openBalanceHistoryCSV(path string) (*os.File, *errors.Error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New(errors.InvalidArguments, "expected a readable balance history CSV file", errors.CatValidation, false, err)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New(errors.InvalidArguments, "failed to open balance history CSV", errors.CatValidation, false, err)
	}
	if err := validateBalanceHistoryCSV(file); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func validateBalanceHistoryCSV(file *os.File) *errors.Error {
	reader := csv.NewReader(file)
	reader.ReuseRecord = true
	header, err := reader.Read()
	if err != nil || len(header) < 2 {
		return errors.New(errors.InvalidArguments, "expected a balance history CSV with at least two columns", errors.CatValidation, false, err)
	}
	hasRows := false
	for {
		_, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New(errors.InvalidArguments, "invalid balance history CSV", errors.CatValidation, false, err)
		}
		hasRows = true
	}
	if !hasRows {
		return errors.New(errors.InvalidArguments, "balance history CSV has no data rows", errors.CatValidation, false, nil)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return errors.New(errors.InternalError, "failed to rewind balance history CSV", errors.CatInternal, false, err)
	}
	return nil
}

var accountsRecentBalancesCmd = &cobra.Command{
	Use:   "recent-balances",
	Short: "Get recent daily balances for all accounts",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "accounts.recent-balances", "failed to get recent balances",
			func(ctx context.Context, svc *monarch.Service) ([]monarch.AccountRecentBalance, error) {
				if historyFrom == "" {
					historyFrom = time.Now().AddDate(0, 0, -31).Format("2006-01-02")
				}
				return svc.GetAccountRecentBalances(ctx, historyFrom)
			},
			func(_ []monarch.AccountRecentBalance) {
				fmt.Println("Recent daily balances fetched.")
			})
	},
}

var accountsSnapshotsCmd = &cobra.Command{
	Use:   "snapshots",
	Short: "Get net value snapshots by account type",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "accounts.snapshots", "failed to get snapshots",
			func(ctx context.Context, svc *monarch.Service) (any, error) {
				if historyFrom == "" {
					historyFrom = time.Now().AddDate(-1, 0, 0).Format("2006-01-02")
				}
				return svc.GetSnapshotsByAccountType(ctx, historyFrom, timeframe)
			},
			func(_ any) {
				fmt.Println("Account type snapshots fetched.")
			})
	},
}

var accountsAggregateSnapshotsCmd = &cobra.Command{
	Use:   "aggregate-snapshots",
	Short: "Get aggregate net value snapshots",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "accounts.aggregate-snapshots", "failed to get aggregate snapshots",
			func(ctx context.Context, svc *monarch.Service) (any, error) {
				return svc.GetAggregateSnapshots(ctx, historyFrom, historyTo, accountType)
			},
			func(_ any) {
				fmt.Println("Aggregate snapshots fetched.")
			})
	},
}

var networthCmd = &cobra.Command{
	Use:   "networth",
	Short: "Get net worth history over time",
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "networth", "failed to get net worth data",
			func(ctx context.Context, svc *monarch.Service) (any, error) {
				return svc.GetAggregateSnapshots(ctx, historyFrom, historyTo, accountType)
			},
			func(_ any) {
				fmt.Println("Net worth snapshots fetched.")
			})
	},
}
