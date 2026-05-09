// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/config"
)

const (
	WSPath  = "/webservice/rest/server.php"
	DocsURL = "https://moodledev.io/docs/5.0/apis"
)

// Client calls Moodle web service functions over the REST endpoint.
//
// Moodle's API is RPC-style: every call POSTs to /webservice/rest/server.php
// with the function name in the query string and arguments as form-encoded
// body params. Errors return HTTP 200 with a JSON body containing
// `exception`, `errorcode`, and `message`.
type Client struct {
	Config     *config.Config
	HTTPClient *http.Client
	DryRun     bool
}

type APIError struct {
	HTTPStatus int
	Exception  string `json:"exception"`
	ErrorCode  string `json:"errorcode"`
	Message    string `json:"message"`
	DebugInfo  string `json:"debuginfo,omitempty"`
}

func (e *APIError) Error() string {
	parts := []string{"Moodle API error"}
	if e.HTTPStatus > 0 && e.HTTPStatus != 200 {
		parts = append(parts, fmt.Sprintf("HTTP %d", e.HTTPStatus))
	}
	if e.ErrorCode != "" {
		parts = append(parts, "code "+e.ErrorCode)
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	return strings.Join(parts, ": ")
}

type AuthRequiredError struct{ Reason string }

func (e *AuthRequiredError) Error() string { return "Moodle auth missing: " + e.Reason }

func New(cfg *config.Config, timeout time.Duration) *Client {
	return &Client{Config: cfg, HTTPClient: &http.Client{Timeout: timeout}}
}

// Call invokes a Moodle web service function. params are form-encoded
// argument values; the caller is responsible for shaping nested struct/array
// keys per Moodle's bracket convention (e.g. courses[0][fullname]).
func (c *Client) Call(ctx context.Context, function string, params url.Values) (json.RawMessage, error) {
	if err := c.Config.Validate(); err != nil {
		return nil, &AuthRequiredError{Reason: err.Error()}
	}
	if function == "" {
		return nil, errors.New("Moodle wsfunction name is required")
	}

	q := url.Values{}
	q.Set("wstoken", c.Config.Token)
	q.Set("wsfunction", function)
	q.Set("moodlewsrestformat", "json")

	target := c.Config.BaseURL + WSPath + "?" + q.Encode()
	body := strings.NewReader(params.Encode())

	if c.DryRun {
		return marshalDryRun(function, target, params)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, body)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Moodle: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, &APIError{HTTPStatus: resp.StatusCode, Message: string(raw)}
	}
	if apiErr := decodeAPIError(raw); apiErr != nil {
		apiErr.HTTPStatus = resp.StatusCode
		return nil, apiErr
	}
	return raw, nil
}

// decodeAPIError peeks the response body for Moodle's error envelope.
// A successful response is either an array, an object without an
// `exception` field, or null.
func decodeAPIError(raw []byte) *APIError {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || strings.HasPrefix(trimmed, "[") {
		return nil
	}
	var probe struct {
		Exception string `json:"exception"`
		ErrorCode string `json:"errorcode"`
		Message   string `json:"message"`
		DebugInfo string `json:"debuginfo"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil
	}
	if probe.Exception == "" && probe.ErrorCode == "" {
		return nil
	}
	return &APIError{
		Exception: probe.Exception,
		ErrorCode: probe.ErrorCode,
		Message:   probe.Message,
		DebugInfo: probe.DebugInfo,
	}
}

func marshalDryRun(fn, target string, params url.Values) (json.RawMessage, error) {
	flat := map[string]string{}
	for k := range params {
		flat[k] = params.Get(k)
	}
	return json.Marshal(map[string]any{
		"dry_run":    true,
		"wsfunction": fn,
		"url":        target,
		"params":     flat,
	})
}

// SetIndexed adds a Moodle bracket-style key like courses[0][fullname]=Foo.
func SetIndexed(p url.Values, base string, index int, field, value string) {
	if value == "" {
		return
	}
	p.Set(fmt.Sprintf("%s[%d][%s]", base, index, field), value)
}

// SetIndexedInt adds an integer-valued bracket key.
func SetIndexedInt(p url.Values, base string, index int, field string, value int) {
	p.Set(fmt.Sprintf("%s[%d][%s]", base, index, field), strconv.Itoa(value))
}

// IsAuthError reports whether err is an AuthRequiredError.
func IsAuthError(err error) bool {
	var auth *AuthRequiredError
	return errors.As(err, &auth)
}
