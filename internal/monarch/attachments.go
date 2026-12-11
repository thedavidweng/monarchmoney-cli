package monarch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/thedavidweng/monarchmoney-cli/internal/errors"
	"github.com/thedavidweng/monarchmoney-cli/internal/graphql"
	"github.com/thedavidweng/monarchmoney-cli/queries"
)

var (
	GetAttachmentUploadPostMutation = queries.Get("transactions/get_attachment_upload_post.graphql")
	CreateAttachmentMutation        = queries.Get("transactions/create_attachment.graphql")
	GetAttachmentDetailsQuery       = queries.Get("transactions/attachment_show.graphql")
	DeleteAttachmentMutation        = queries.Get("transactions/attachment_delete.graphql")
	newAttachmentRequest            = http.NewRequestWithContext
	attachmentUploadClient          = &http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	attachmentDownloadClient = &http.Client{Timeout: 30 * time.Second}
)

type Attachment struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Extension string `json:"extension"`
	URL       string `json:"url"`
	SizeBytes int    `json:"size_bytes"`
}

func (s *Service) ListTransactionAttachments(ctx context.Context, txID string) ([]Attachment, error) {
	var resp struct {
		GetTransaction struct {
			Attachments []struct {
				ID               string `json:"id"`
				Extension        string `json:"extension"`
				Filename         string `json:"filename"`
				OriginalAssetUrl string `json:"originalAssetUrl"`
				SizeBytes        int    `json:"sizeBytes"`
			} `json:"attachments"`
		} `json:"getTransaction"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "GetTransactionDrawer",
		Query:         GetTransactionQuery,
		Variables:     map[string]any{"id": txID},
	}, &resp)
	if err != nil {
		return nil, err
	}

	attachments := make([]Attachment, len(resp.GetTransaction.Attachments))
	for i, a := range resp.GetTransaction.Attachments {
		attachments[i] = Attachment{
			ID:        a.ID,
			Filename:  a.Filename,
			Extension: a.Extension,
			URL:       a.OriginalAssetUrl,
			SizeBytes: a.SizeBytes,
		}
	}
	return attachments, nil
}

func (s *Service) DownloadAttachment(ctx context.Context, assetURL string, w io.Writer) error {
	req, err := newAttachmentRequest(ctx, "GET", assetURL, nil)
	if err != nil {
		return errors.New(errors.InternalError, "failed to create download request", errors.CatInternal, false, err)
	}

	client := attachmentDownloadClient
	resp, err := client.Do(req)
	if err != nil {
		return errors.New(errors.NetworkUnreachable, "failed to reach attachment URL", errors.CatNetwork, true, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return errors.New(errors.APIError, "failed to download attachment", errors.CatAPI, false, nil)
	}

	_, err = io.Copy(w, resp.Body)
	return err
}

func (s *Service) GetTransactionAttachment(ctx context.Context, attachmentID string) (*Attachment, error) {
	var resp struct {
		TransactionAttachment *struct {
			ID               string `json:"id"`
			Extension        string `json:"extension"`
			Filename         string `json:"filename"`
			OriginalAssetURL string `json:"originalAssetUrl"`
			SizeBytes        int    `json:"sizeBytes"`
		} `json:"transactionAttachment"`
	}

	err := s.Client.Do(ctx, &graphql.Request{
		OperationName: "Mobile_GetAttachmentDetails",
		Query:         GetAttachmentDetailsQuery,
		Variables:     map[string]any{"attachmentId": attachmentID},
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.TransactionAttachment == nil {
		return nil, errors.New(errors.ResourceNotFound, "attachment not found", errors.CatAPI, false, nil)
	}
	a := resp.TransactionAttachment
	return &Attachment{ID: a.ID, Filename: a.Filename, Extension: a.Extension, URL: a.OriginalAssetURL, SizeBytes: a.SizeBytes}, nil
}

func (s *Service) DeleteTransactionAttachment(ctx context.Context, attachmentID string) error {
	var resp struct {
		DeleteTransactionAttachment struct {
			Deleted bool `json:"deleted"`
		} `json:"deleteTransactionAttachment"`
	}

	err := s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Web_TransactionDrawerDeleteAttachment",
		Query:         DeleteAttachmentMutation,
		Variables:     map[string]any{"id": attachmentID},
	}, &resp)
	if err != nil {
		return err
	}
	if !resp.DeleteTransactionAttachment.Deleted {
		return errors.New(errors.APIError, "failed to delete attachment", errors.CatAPI, false, nil)
	}
	return nil
}

type attachmentUploadPost struct {
	URL               string `json:"url"`
	Fields            string `json:"fields"`
	StorageProviderID string `json:"storageProviderId"`
}

func (s *Service) UploadAttachment(ctx context.Context, txID, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return errors.New(errors.InternalError, "failed to read attachment file", errors.CatInternal, false, err)
	}
	basename := filepath.Base(path)
	suffix := filepath.Ext(basename)
	filename := strings.TrimSuffix(basename, suffix)
	extension := strings.ToLower(strings.TrimPrefix(suffix, "."))
	if extension == "" {
		extension = attachmentExtension(content)
	}
	if filename == "" || extension == "" {
		return errors.New(errors.InvalidArguments, "attachment needs a filename and a supported file extension", errors.CatValidation, false, nil)
	}

	var signed struct {
		GetTransactionAttachmentUploadPresignedPost struct {
			Post   *attachmentUploadPost `json:"presignedPost"`
			Errors json.RawMessage       `json:"errors"`
		} `json:"getTransactionAttachmentUploadPresignedPost"`
	}
	err = s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_GetTransactionAttachmentUploadPresignedPost",
		Query:         GetAttachmentUploadPostMutation,
		Variables: map[string]any{"input": map[string]any{
			"transactionId": txID,
			"extension":     extension,
		}},
	}, &signed)
	if err != nil {
		return attachmentStageError("failed to sign attachment upload", err)
	}
	signing := signed.GetTransactionAttachmentUploadPresignedPost
	if message := payloadErrorMessage(signing.Errors); message != "" {
		return errors.New(errors.APIError, "failed to sign attachment upload: "+message, errors.CatAPI, false, nil)
	}
	if signing.Post == nil || signing.Post.StorageProviderID == "" {
		return errors.New(errors.APISchemaChanged, "attachment signing response missing upload information", errors.CatAPI, false, nil)
	}

	if err := postAttachment(ctx, signing.Post, filename+"."+extension, content); err != nil {
		return err
	}

	var created struct {
		CreateTransactionAttachment struct {
			Attachment struct {
				ID string `json:"id"`
			} `json:"attachment"`
			Errors json.RawMessage `json:"errors"`
		} `json:"createTransactionAttachment"`
	}
	err = s.Client.DoMutation(ctx, &graphql.Request{
		OperationName: "Common_CreateTransactionAttachment",
		Query:         CreateAttachmentMutation,
		Variables: map[string]any{"input": map[string]any{
			"extension":         extension,
			"transactionId":     txID,
			"filename":          filename,
			"storageProvider":   "s3",
			"storageProviderId": signing.Post.StorageProviderID,
			"sizeBytes":         len(content),
		}},
	}, &created)
	if err != nil {
		return attachmentStageError("failed to register attachment", err)
	}
	registration := created.CreateTransactionAttachment
	if message := payloadErrorMessage(registration.Errors); message != "" {
		return errors.New(errors.APIError, "failed to register attachment: "+message, errors.CatAPI, false, nil)
	}
	if registration.Attachment.ID == "" {
		return errors.New(errors.APISchemaChanged, "attachment registration response missing attachment ID", errors.CatAPI, false, nil)
	}
	return nil
}

func attachmentExtension(content []byte) string {
	switch http.DetectContentType(content) {
	case "application/pdf":
		return "pdf"
	case "image/jpeg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/webp":
		return "webp"
	case "image/bmp":
		return "bmp"
	}
	return ""
}

func attachmentStageError(stage string, err error) error {
	if e, ok := err.(*errors.Error); ok {
		detail := *e
		detail.Message = stage + ": " + e.Message
		return &detail
	}
	return errors.New(errors.APIError, stage, errors.CatAPI, false, err)
}

func postAttachment(ctx context.Context, post *attachmentUploadPost, filename string, content []byte) error {
	destination, err := url.Parse(post.URL)
	if err != nil || destination.Scheme != "https" || destination.Hostname() == "" || destination.User != nil {
		return errors.New(errors.APISchemaChanged, "attachment signing response has an invalid HTTPS upload URL", errors.CatAPI, false, nil)
	}
	var fields map[string]string
	if err := json.Unmarshal([]byte(post.Fields), &fields); err != nil || len(fields) == 0 {
		return errors.New(errors.APISchemaChanged, "attachment signing response has invalid upload form fields", errors.CatAPI, false, nil)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writeAttachmentForm(writer, fields, filename, content); err != nil {
		return errors.New(errors.InternalError, "failed to build attachment upload form", errors.CatInternal, false, err)
	}
	req, err := newAttachmentRequest(ctx, http.MethodPost, destination.String(), &body)
	if err != nil {
		return errors.New(errors.InternalError, "failed to create attachment upload request", errors.CatInternal, false, err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := attachmentUploadClient.Do(req)
	if err != nil {
		return errors.New(errors.NetworkUnreachable, "failed to reach attachment storage", errors.CatNetwork, true, nil)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(errors.APIError, fmt.Sprintf("attachment storage returned HTTP %d", resp.StatusCode), errors.CatAPI, false, nil)
	}
	return nil
}

func writeAttachmentForm(writer *multipart.Writer, fields map[string]string, filename string, content []byte) error {
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if err := writer.WriteField(key, fields[key]); err != nil {
			return err
		}
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", multipart.FileContentDisposition("file", filename))
	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = http.DetectContentType(content)
	}
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	if _, err := part.Write(content); err != nil {
		return err
	}
	return writer.Close()
}

func escapeFormQuotes(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
