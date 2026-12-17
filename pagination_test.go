package linode

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestListAllInstances(t *testing.T) {
	var pages []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		mu.Lock()
		pages = append(pages, page)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if page == "1" {
			fmt.Fprint(w, `{"data":[{"id":1}],"page":1,"pages":2,"results":2}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":2}],"page":2,"pages":2,"results":2}`)
	}))
	defer server.Close()

	client, err := NewClient("token", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	instances, err := client.ListAllInstances(context.Background(), ListOptions{PageSize: 25})
	if err != nil {
		t.Fatal(err)
	}
	if len(instances) != 2 || instances[0].ID != 1 || instances[1].ID != 2 {
		t.Fatalf("instances = %+v", instances)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("pages requested = %v", pages)
	}
}
