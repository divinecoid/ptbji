package roboflow

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fake imitates api.roboflow.com. The project list shape is an assumption: the
// documentation does not show it.
func fake(t *testing.T, projects string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("key must not be sent in the URL: %q", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/":
			io.WriteString(w, `{"welcome":"hi","workspace":"divine"}`)
		case "/divine":
			io.WriteString(w, projects)
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestCheck(t *testing.T) {
	ok := `{"workspace":{"projects":[{"id":"divine/bji","name":"BJI","type":"classification","images":12,"versions":1}]}}`
	server := fake(t, ok)
	defer server.Close()
	ctx := context.Background()

	if s := New(server.URL, "").Check(ctx); s.Configured || s.Connected || s.Error != "" {
		t.Fatalf("no key: %+v", s)
	}
	if s := New(server.URL, "bad").Check(ctx); !s.Configured || s.Connected || s.Error != errKey.Error() {
		t.Fatalf("bad key: %+v", s)
	}
	s := New(server.URL, " good\n").Check(ctx)
	if !s.Connected || s.Workspace != "divine" || len(s.Projects) != 1 || s.Projects[0].Images != 12 || s.Error != "" {
		t.Fatalf("good key: %+v", s)
	}
}

func TestUnexpectedProjectListStaysConnected(t *testing.T) {
	server := fake(t, `{"workspace":"something else"}`)
	defer server.Close()
	s := New(server.URL, "good").Check(context.Background())
	if !s.Connected || s.Error == "" {
		t.Fatalf("%+v", s)
	}
}

func TestUnreachableDoesNotLeakKey(t *testing.T) {
	s := New("http://127.0.0.1:1", "secret-key").Check(context.Background())
	if s.Connected || s.Error != errUnreachable.Error() || strings.Contains(s.Error, "secret") {
		t.Fatalf("%+v", s)
	}
}
