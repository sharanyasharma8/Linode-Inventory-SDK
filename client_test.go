package linode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientRequiresToken(t *testing.T) {
	if _, err := NewClient(" "); err == nil {
		t.Fatal("expected an error for an empty token")
	}
}

func TestClientHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "test-sdk" {
			t.Errorf("User-Agent = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[],"page":1,"pages":1,"results":0}`))
	}))
	defer server.Close()

	client, err := NewClient("test-token", WithBaseURL(server.URL), WithUserAgent("test-sdk"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListInstances(context.Background(), ListOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestClientOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  Option
	}{
		{name: "bad URL", opt: WithBaseURL("not a URL")},
		{name: "nil HTTP client", opt: WithHTTPClient(nil)},
		{name: "empty user agent", opt: WithUserAgent(" ")},
		{name: "too many retries", opt: WithMaxRetries(6)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewClient("token", test.opt); err == nil {
				t.Fatal("expected an option error")
			}
		})
	}
}
