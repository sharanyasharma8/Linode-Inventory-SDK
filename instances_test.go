package linode

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestListInstances(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linode/instances" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("page_size") != "25" {
			t.Errorf("query = %v", r.URL.Query())
		}
		var filter map[string]any
		if err := json.Unmarshal([]byte(r.Header.Get("X-Filter")), &filter); err != nil {
			t.Fatal(err)
		}
		if filter["status"] != "running" {
			t.Errorf("filter = %v", filter)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[{"id":42,"label":"web-1","region":"us-east","type":"g6-standard-1","status":"running","ipv4":["192.0.2.1"],"specs":{"vcpus":2}}],"page":2,"pages":3,"results":51}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	page, err := client.ListInstances(context.Background(), ListOptions{
		Page:     2,
		PageSize: 25,
		Filter:   map[string]any{"status": "running"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Page != 2 || page.Pages != 3 || page.Results != 51 {
		t.Fatalf("page metadata = %+v", page)
	}
	if len(page.Data) != 1 || page.Data[0].ID != 42 || page.Data[0].Specs.VCPUs != 2 {
		t.Fatalf("data = %+v", page.Data)
	}
}

func TestListOptionsValidation(t *testing.T) {
	client, err := NewClient("token")
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []ListOptions{{Page: -1}, {PageSize: 24}, {PageSize: 501}} {
		if _, err := client.ListInstances(context.Background(), opts); err == nil {
			t.Errorf("expected validation error for %+v", opts)
		}
	}
}

func TestGetInstance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linode/instances/42" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":42,"label":"web-1","region":"us-east"}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	instance, err := client.GetInstance(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if instance.ID != 42 || instance.Label != "web-1" {
		t.Fatalf("instance = %+v", instance)
	}
	if _, err := client.GetInstance(context.Background(), 0); err == nil {
		t.Fatal("expected invalid ID error")
	}
}

func TestListRegions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/regions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[{"id":"us-east","label":"Newark, NJ","country":"us","status":"ok"}],"page":1,"pages":1,"results":1}`))
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	regions, err := client.ListRegions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(regions) != 1 || regions[0].ID != "us-east" {
		t.Fatalf("regions = %+v", regions)
	}
}

func TestFilterEncodingError(t *testing.T) {
	client, err := NewClient("token", WithBaseURL("http://localhost"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ListInstances(context.Background(), ListOptions{Filter: map[string]any{"bad": make(chan int)}})
	if err == nil {
		t.Fatal("expected filter encoding error")
	}
}

func TestQueryEncoding(t *testing.T) {
	query := url.Values{}
	query.Set("name", "report+final.txt")
	if got := query.Encode(); got != "name=report%2Bfinal.txt" {
		t.Fatalf("query = %q", got)
	}
}
