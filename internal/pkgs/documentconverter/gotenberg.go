package documentconverter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// ErrOutputTooLarge means the converted PDF exceeds the configured attachment limit.
var ErrOutputTooLarge = errors.New("documentconverter: converted PDF exceeds the configured size limit")

// Converter turns supported office files into a PDF document.
type Converter interface {
	ConvertToPDF(ctx context.Context, filename string, source []byte, maxBytes int64) ([]byte, string, error)
}

// GotenbergClient calls Gotenberg's authenticated built-in /forms/convert route.
type GotenbergClient struct {
	endpoint string
	username string
	password string
	http     *http.Client
}

// NewGotenbergClient creates a client for a Gotenberg service base URL.
func NewGotenbergClient(baseURL, username, password string, timeout time.Duration) *GotenbergClient {
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	return &GotenbergClient{
		endpoint: strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/forms/convert",
		username: username,
		password: password,
		http:     &http.Client{Timeout: timeout},
	}
}

// ConvertToPDF sends a DOCX/PPTX in multipart field "files" and returns PDF bytes.
// The returned warning header should be logged by the caller for layout diagnostics.
func (c *GotenbergClient) ConvertToPDF(ctx context.Context, filename string, source []byte, maxBytes int64) ([]byte, string, error) {
	if len(source) == 0 {
		return nil, "", errors.New("documentconverter: source document is empty")
	}
	if maxBytes < 1 {
		return nil, "", errors.New("documentconverter: maxBytes must be positive")
	}

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("files", filename)
	if err != nil {
		return nil, "", fmt.Errorf("create conversion form: %w", err)
	}
	if _, err := part.Write(source); err != nil {
		return nil, "", fmt.Errorf("write conversion form: %w", err)
	}
	if err := form.Close(); err != nil {
		return nil, "", fmt.Errorf("close conversion form: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, &body)
	if err != nil {
		return nil, "", fmt.Errorf("create conversion request: %w", err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Accept", "application/pdf")
	req.SetBasicAuth(c.username, c.password)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("call Gotenberg: %w", err)
	}
	defer resp.Body.Close()
	warnings := resp.Header.Get("Gotenberg-Warnings")
	if resp.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, warnings, fmt.Errorf("Gotenberg returned %s: %s", resp.Status, strings.TrimSpace(string(message)))
	}

	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/pdf" {
		return nil, warnings, fmt.Errorf("Gotenberg returned unexpected content type %q", resp.Header.Get("Content-Type"))
	}
	pdf, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, warnings, fmt.Errorf("read converted PDF: %w", err)
	}
	if int64(len(pdf)) > maxBytes {
		return nil, warnings, ErrOutputTooLarge
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, warnings, errors.New("Gotenberg response does not contain a valid PDF header")
	}
	return pdf, warnings, nil
}
