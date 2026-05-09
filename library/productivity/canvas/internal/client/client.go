// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/mvanhorn/printing-press-library/library/productivity/canvas/internal/config"
)

const (
	APIPrefix = "/api/v1"
	DocsURL   = "https://canvas.instructure.com/doc/api/"
)

// Client is a thin HTTP client for the Canvas LMS REST API.
type Client struct {
	Config     *config.Config
	HTTPClient *http.Client
	DryRun     bool
}

type APIError struct {
	StatusCode int
	Body       json.RawMessage
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Canvas API error HTTP %d: %s", e.StatusCode, string(e.Body))
}

type AuthRequiredError struct{ Reason string }

func (e *AuthRequiredError) Error() string { return "Canvas auth missing: " + e.Reason }

func New(cfg *config.Config, timeout time.Duration) *Client {
	return &Client{Config: cfg, HTTPClient: &http.Client{Timeout: timeout}}
}

// Do sends a request to Canvas. method is the HTTP verb. path is the
// API path (with or without /api/v1 prefix). query is optional URL
// query params. body is optional and JSON-encoded.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	if err := c.Config.Validate(); err != nil {
		return nil, &AuthRequiredError{Reason: err.Error()}
	}
	if !strings.HasPrefix(path, APIPrefix) && !strings.HasPrefix(path, "http") {
		path = APIPrefix + path
	}
	u := c.Config.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encoding request body: %w", err)
		}
		reqBody = bytes.NewReader(buf)
	}

	if c.DryRun {
		return marshalDryRun(method, u, body)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Config.Token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Canvas: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: raw}
	}
	if len(raw) == 0 {
		raw = []byte("null")
	}
	return raw, nil
}

// PaginatedGet follows Canvas Link-header pagination and returns all pages
// as a single concatenated JSON array. Canvas list endpoints return arrays;
// the next-page URL is in the Link header (rel="next").
func (c *Client) PaginatedGet(ctx context.Context, path string, query url.Values, max int) (json.RawMessage, error) {
	if err := c.Config.Validate(); err != nil {
		return nil, &AuthRequiredError{Reason: err.Error()}
	}
	if !strings.HasPrefix(path, APIPrefix) {
		path = APIPrefix + path
	}
	next := c.Config.BaseURL + path
	if len(query) > 0 {
		next += "?" + query.Encode()
	}

	if c.DryRun {
		return marshalDryRun("GET", next, nil)
	}

	all := []json.RawMessage{}
	for next != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, next, nil)
		if err != nil {
			return nil, fmt.Errorf("building request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.Config.Token)
		req.Header.Set("Accept", "application/json")
		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("calling Canvas: %w", err)
		}
		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response: %w", err)
		}
		if resp.StatusCode >= 400 {
			return nil, &APIError{StatusCode: resp.StatusCode, Body: raw}
		}
		var page []json.RawMessage
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, fmt.Errorf("decoding page (expected JSON array): %w", err)
		}
		all = append(all, page...)
		if max > 0 && len(all) >= max {
			all = all[:max]
			break
		}
		next = nextPageURL(resp.Header.Get("Link"))
	}

	out, err := json.Marshal(all)
	if err != nil {
		return nil, fmt.Errorf("encoding combined pages: %w", err)
	}
	return out, nil
}

var linkRelNextRE = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func nextPageURL(linkHeader string) string {
	if linkHeader == "" {
		return ""
	}
	m := linkRelNextRE.FindStringSubmatch(linkHeader)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func marshalDryRun(method, urlStr string, body any) (json.RawMessage, error) {
	payload := map[string]any{
		"dry_run": true,
		"method":  method,
		"url":     urlStr,
	}
	if body != nil {
		payload["body"] = body
	}
	return json.Marshal(payload)
}

// IsAuthError reports whether err is an AuthRequiredError.
func IsAuthError(err error) bool {
	var auth *AuthRequiredError
	return errors.As(err, &auth)
}
