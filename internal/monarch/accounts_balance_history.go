package monarch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"time"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var (
	GetAccountHistoryQuery        = queries.Get("accounts/history.graphql")
	ParseBalanceHistoryMutation   = queries.Get("accounts/parse_balance_history.graphql")
	GetBalanceHistorySessionQuery = queries.Get("accounts/balance_history_session.graphql")
	newBalanceHistoryRequest      = http.NewRequestWithContext
	createBalanceHistoryFormFile  = func(w *multipart.Writer, field, filename string) (io.Writer, error) {
		return createMultipartFormFile(w, field, filename, "text/csv")
	}
)

func createMultipartFormFile(w *multipart.Writer, field, filename, contentType string) (io.Writer, error) {
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, field, escapeFormQuotes(filename)))
	header.Set("Content-Type", contentType)
	return w.CreatePart(header)
}

type HistoryRecord struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
}

func (s *Service) GetAccountHistory(ctx context.Context, accountID, startDate, endDate string) ([]HistoryRecord, error) {
	var resp struct {
		Account struct {
			ID string `json:"id"`
		} `json:"account"`
		Snapshots []struct {
			Date          string  `json:"date"`
			SignedBalance float64 `json:"signedBalance"`
		} `json:"snapshots"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "GetAccountHistory",
		Query:         GetAccountHistoryQuery,
		Variables:     map[string]any{"id": accountID},
	}, &resp)
	if err != nil {
		if apiErr, ok := err.(*errors.Error); ok && apiErr.Code == errors.APIError && apiErr.Message == "Not found" {
			return nil, errors.New(errors.ResourceNotFound, "account not found", errors.CatAPI, false, err)
		}
		return nil, err
	}
	if resp.Account.ID == "" {
		return nil, errors.New(errors.ResourceNotFound, "account not found", errors.CatAPI, false, nil)
	}

	history := make([]HistoryRecord, 0, len(resp.Snapshots))
	for _, snapshot := range resp.Snapshots {
		if snapshot.Date < startDate || (endDate != "" && snapshot.Date > endDate) {
			continue
		}
		history = append(history, HistoryRecord{
			Date:   snapshot.Date,
			Amount: snapshot.SignedBalance,
		})
	}

	return history, nil
}

var (
	balanceHistoryUploadURL   = "https://api.monarch.com/account-balance-history/upload/"
	balanceHistoryPollDelay   = 10 * time.Second
	balanceHistoryPollTimeout = 300 * time.Second
)

func (s *Service) UploadAccountBalanceHistory(ctx context.Context, id string, r io.Reader) error {
	csv, err := io.ReadAll(r)
	if err != nil {
		return errors.New(errors.InternalError, "failed to read balance history CSV", errors.CatInternal, false, err)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := createBalanceHistoryFormFile(writer, "files", "upload.csv")
	if err != nil {
		return err
	}
	if _, err := part.Write(csv); err != nil {
		return errors.New(errors.InternalError, "failed to write balance history CSV", errors.CatInternal, false, err)
	}
	mapping, err := json.Marshal(map[string]string{"upload.csv": id})
	if err != nil {
		return errors.New(errors.InternalError, "failed to encode account mapping", errors.CatInternal, false, err)
	}
	if err := writer.WriteField("account_files_mapping", string(mapping)); err != nil {
		return errors.New(errors.InternalError, "failed to write account mapping", errors.CatInternal, false, err)
	}
	if err := writer.Close(); err != nil {
		return errors.New(errors.InternalError, "failed to finalize upload body", errors.CatInternal, false, err)
	}

	sessionKey, err := s.postBalanceHistoryCSV(ctx, body, writer.FormDataContentType())
	if err != nil {
		return err
	}

	var parseResp struct {
		ParseBalanceHistory struct {
			UploadBalanceHistorySession struct {
				Status string `json:"status"`
			} `json:"uploadBalanceHistorySession"`
		} `json:"parseBalanceHistory"`
	}
	err = s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Web_ParseUploadBalanceHistorySession",
		Query:         ParseBalanceHistoryMutation,
		Variables:     map[string]any{"input": map[string]any{"sessionKey": sessionKey}},
	}, &parseResp)
	if err != nil {
		return err
	}
	if parseResp.ParseBalanceHistory.UploadBalanceHistorySession.Status == "completed" {
		return nil
	}

	for deadline := time.Now().Add(balanceHistoryPollTimeout); time.Now().Before(deadline); {
		select {
		case <-ctx.Done():
			return errors.New(errors.NetworkTimeout, "request canceled while waiting for balance history parse", errors.CatNetwork, false, ctx.Err())
		case <-time.After(balanceHistoryPollDelay):
		}

		var statusResp struct {
			UploadBalanceHistorySession struct {
				Status string `json:"status"`
			} `json:"uploadBalanceHistorySession"`
		}
		err := s.Client.Do(ctx, &graphql.Request{
			OperationName: "Web_GetUploadBalanceHistorySession",
			Query:         GetBalanceHistorySessionQuery,
			Variables:     map[string]any{"sessionKey": sessionKey},
		}, &statusResp)
		if err != nil {
			return err
		}
		if statusResp.UploadBalanceHistorySession.Status == "completed" {
			return nil
		}
	}

	return errors.New(errors.APIError, "balance history upload session did not complete in time", errors.CatAPI, true, nil)
}

func (s *Service) postBalanceHistoryCSV(ctx context.Context, body *bytes.Buffer, contentType string) (string, error) {
	req, err := newBalanceHistoryRequest(ctx, "POST", balanceHistoryUploadURL, body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Client-Platform", "web")
	req.Header.Set("User-Agent", graphql.UserAgent())
	if token := s.Client.TokenValue(); token != "" {
		req.Header.Set("Authorization", "Token "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", errors.New(errors.NetworkUnreachable, "failed to reach balance history upload endpoint", errors.CatNetwork, true, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", errors.New(errors.APIError, fmt.Sprintf("upload failed with status %d", resp.StatusCode), errors.CatAPI, false, nil)
	}

	var payload struct {
		SessionKey string `json:"session_key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || payload.SessionKey == "" {
		return "", errors.New(errors.APISchemaChanged, "balance history upload response missing session_key", errors.CatAPI, false, err)
	}
	return payload.SessionKey, nil
}
