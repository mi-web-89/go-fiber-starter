package clients

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type capturedRequest struct {
	method      string
	path        string
	contentType string
	auth        string
	custom      string
	body        []byte
}

func TestSendJSON_HeadersAndBody(t *testing.T) {
	captured := make(chan capturedRequest, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		captured <- capturedRequest{
			method:      r.Method,
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			auth:        r.Header.Get("Authorization"),
			custom:      r.Header.Get("X-Custom-Header"),
			body:        body,
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := InitHTTPClient(server.URL, 5, map[string]string{
		"Authorization":   "Bearer test-key",
		"X-Custom-Header": "custom-value",
	})

	res, err := client.SendJSON(context.Background(), "/chat/completions", http.MethodPost, map[string]any{
		"model": "test-model",
	})
	require.NoError(t, err)
	require.Equal(t, `{"ok":true}`, res)

	got := <-captured
	require.Equal(t, http.MethodPost, got.method)
	require.Equal(t, "/chat/completions", got.path)
	require.Equal(t, "application/json", got.contentType)
	require.Equal(t, "Bearer test-key", got.auth)
	require.Equal(t, "custom-value", got.custom)

	var body map[string]any
	require.NoError(t, json.Unmarshal(got.body, &body))
	require.Equal(t, "test-model", body["model"])
}

func TestSendFormEncoded_HeadersAndBody(t *testing.T) {
	captured := make(chan capturedRequest, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		captured <- capturedRequest{
			method:      r.Method,
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			custom:      r.Header.Get("Key"),
			body:        body,
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := InitHTTPClient(server.URL, 5, map[string]string{
		"Key": "form-key",
	})

	res, err := client.SendFormEncoded(context.Background(), "/calculate", http.MethodPost, map[string]string{
		"origin": "10",
	})
	require.NoError(t, err)
	require.Equal(t, `{"ok":true}`, res)

	got := <-captured
	require.Equal(t, http.MethodPost, got.method)
	require.Equal(t, "/calculate", got.path)
	require.Equal(t, "application/x-www-form-urlencoded", got.contentType)
	require.Equal(t, "form-key", got.custom)
	require.Equal(t, "origin=10", string(got.body))
}

func TestSendJSON_Non2xxReturnsBodyAndError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	defer server.Close()

	client := InitHTTPClient(server.URL, 5, nil)

	res, err := client.SendJSON(context.Background(), "/chat/completions", http.MethodPost, map[string]any{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "401 Unauthorized")
	require.Equal(t, `{"error":"unauthorized"}`, res)
}

func TestSendJSON_ContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := InitHTTPClient(server.URL, 5, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.SendJSON(ctx, "/chat/completions", http.MethodPost, map[string]any{})
	require.ErrorIs(t, err, context.Canceled)
}

func TestSendFormEncoded_ContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := InitHTTPClient(server.URL, 5, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.SendFormEncoded(ctx, "/calculate", http.MethodPost, map[string]string{"origin": "10"})
	require.ErrorIs(t, err, context.Canceled)
}
