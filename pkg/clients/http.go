package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type HTTPClient struct {
	BaseURL string
	Timeout int
	Headers http.Header
}

func InitHTTPClient(baseURL string, timeout int, headers map[string]string) HTTPClient {
	defaultHeaders := make(http.Header, len(headers))
	for key, value := range headers {
		defaultHeaders.Set(key, value)
	}

	return HTTPClient{
		BaseURL: baseURL,
		Timeout: timeout,
		Headers: defaultHeaders,
	}
}

func (h *HTTPClient) SendJSON(ctx context.Context, endpoint, method string, payload map[string]any) (string, error) {
	var body io.Reader

	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return "", err
		}
		body = bytes.NewReader(jsonData)
	}

	return h.doRequest(ctx, method, endpoint, "application/json", body)
}

func (h *HTTPClient) SendFormEncoded(ctx context.Context, endpoint, method string, payload map[string]string) (string, error) {
	var body io.Reader

	if payload != nil {
		values := url.Values{}
		for key, value := range payload {
			values.Set(key, value)
		}
		body = bytes.NewBufferString(values.Encode())
	}

	return h.doRequest(ctx, method, endpoint, "application/x-www-form-urlencoded", body)
}

func (h *HTTPClient) doRequest(ctx context.Context, method, endpoint, contentType string, body io.Reader) (string, error) {
	req, err := http.NewRequestWithContext(ctx, method, h.BaseURL+endpoint, body)
	if err != nil {
		return "", err
	}

	for key, values := range h.Headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	req.Header.Set("Content-Type", contentType)

	client := &http.Client{Timeout: time.Duration(h.Timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	isFailed := resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices

	if isFailed {
		return string(bodyBytes), fmt.Errorf("request failed: %s", resp.Status)
	}

	return string(bodyBytes), nil
}
