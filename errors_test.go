package linode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAPIErrorTypes(t *testing.T) {
	tests := []struct {
		status int
		want   error
	}{
		{401, ErrUnauthorized},
		{403, ErrPermissionDenied},
		{404, ErrNotFound},
		{422, ErrValidation},
		{429, ErrRateLimited},
		{500, ErrServer},
	}
	for _, test := range tests {
		err := newAPIError(test.status, []byte(`{"errors":[{"field":"label","reason":"is required"}]}`))
		if !errors.Is(err, test.want) {
			t.Errorf("status %d: errors.Is returned false", test.status)
		}
		if err.Error() == "" {
			t.Errorf("status %d: empty message", test.status)
		}
	}
}

func TestRateLimitRetry(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"errors":[{"reason":"limited"}]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[],"page":1,"pages":1,"results":0}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListInstances(context.Background(), ListOptions{}); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestServerRetry(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[],"page":1,"pages":1,"results":0}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListInstances(context.Background(), ListOptions{}); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("{"))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListInstances(context.Background(), ListOptions{}); err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestContextCancellation(t *testing.T) {
	client, err := NewClient("token", WithBaseURL("http://127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.ListInstances(ctx, ListOptions{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
}

func TestHTTPTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Write([]byte(`{"data":[],"page":1,"pages":1,"results":0}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL), WithHTTPClient(&http.Client{Timeout: 10 * time.Millisecond}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListInstances(context.Background(), ListOptions{}); err == nil {
		t.Fatal("expected timeout error")
	}
}
