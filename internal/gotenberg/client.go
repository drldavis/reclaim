// Package gotenberg is a minimal client for the Gotenberg HTML→PDF service.
package gotenberg

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

// Render converts an HTML document to PDF via Gotenberg's Chromium route.
// The form file must be named index.html — Gotenberg treats it as the page entry point.
func (c *Client) Render(ctx context.Context, html string) ([]byte, error) {
	return c.render(ctx, []htmlDocument{{filename: "index.html", content: html}})
}

// RenderWithFooter converts an HTML document to PDF and supplies Gotenberg's
// page-aware footer document alongside the page entry point.
func (c *Client) RenderWithFooter(ctx context.Context, html, footerHTML string) ([]byte, error) {
	return c.render(ctx, []htmlDocument{
		{filename: "index.html", content: html},
		{filename: "footer.html", content: footerHTML},
	})
}

type htmlDocument struct {
	filename string
	content  string
}

func (c *Client) render(ctx context.Context, documents []htmlDocument) ([]byte, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for _, document := range documents {
		part, err := w.CreateFormFile("files", document.filename)
		if err != nil {
			return nil, fmt.Errorf("create %s form file: %w", document.filename, err)
		}
		if _, err := part.Write([]byte(document.content)); err != nil {
			return nil, fmt.Errorf("write %s form file: %w", document.filename, err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/forms/chromium/convert/html", &body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call gotenberg: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("gotenberg returned %d: %s", resp.StatusCode, msg)
	}

	pdf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read gotenberg response: %w", err)
	}
	return pdf, nil
}
