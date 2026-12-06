package playclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestReadOnlyEditUsesTheGivenEdit(t *testing.T) {
	id, done, err := ReadOnlyEdit(context.Background(), nil, "com.example.app", " edit-1 ")
	if err != nil || id != "edit-1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	done() // must be a no-op
}

func TestReadOnlyEditOpensAndDeletesATemporaryEdit(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			_, _ = w.Write([]byte(`{"id":"temp-1"}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	service, err := NewServiceWithClient(context.Background(), server.Client(), server.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	id, done, err := ReadOnlyEdit(context.Background(), service, "com.example.app", "")
	if err != nil || id != "temp-1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	done()
	got := strings.Join(calls, "\n")
	if !strings.Contains(got, "POST /androidpublisher/v3/applications/com.example.app/edits") ||
		!strings.Contains(got, "DELETE /androidpublisher/v3/applications/com.example.app/edits/temp-1") {
		t.Fatalf("calls:\n%s", got)
	}
}
