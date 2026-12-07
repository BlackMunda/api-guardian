package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeGitHub implements the three endpoints we use, in memory.
type fakeGitHub struct {
	comments []comment
	calls    []string // "METHOD path" log
	nextID   int64
	headers  http.Header
	failWith int // if non-zero, every request gets this status
}

func (f *fakeGitHub) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		f.headers = r.Header.Clone()
		if f.failWith != 0 {
			http.Error(w, `{"message":"nope"}`, f.failWith)
			return
		}
		switch {
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/issues/7/comments"):
			page := 1
			fmt.Sscanf(r.URL.Query().Get("page"), "%d", &page)
			start, end := (page-1)*perPage, page*perPage
			if start > len(f.comments) {
				start = len(f.comments)
			}
			if end > len(f.comments) {
				end = len(f.comments)
			}
			json.NewEncoder(w).Encode(f.comments[start:end])
		case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/issues/7/comments"):
			var in map[string]string
			json.NewDecoder(r.Body).Decode(&in)
			f.nextID++
			f.comments = append(f.comments, comment{ID: f.nextID, Body: in["body"]})
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{}`))
		case r.Method == "PATCH" && strings.Contains(r.URL.Path, "/issues/comments/"):
			var in map[string]string
			json.NewDecoder(r.Body).Decode(&in)
			var id int64
			fmt.Sscanf(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:], "%d", &id)
			for i := range f.comments {
				if f.comments[i].ID == id {
					f.comments[i].Body = in["body"]
				}
			}
			w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
}

func setup(t *testing.T) (*Client, *fakeGitHub, Target) {
	f := &fakeGitHub{}
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, Token: "secret-token"}, f, Target{"octo", "demo", 7}
}

const marker = "<!-- m -->"

func TestUpsertCreatesThenUpdates(t *testing.T) {
	c, f, target := setup(t)
	ctx := context.Background()

	got, err := c.UpsertComment(ctx, target, marker, marker+"first")
	if err != nil || got != "created" {
		t.Fatalf("first call = %q, %v; want created", got, err)
	}
	got, err = c.UpsertComment(ctx, target, marker, marker+"second")
	if err != nil || got != "updated" {
		t.Fatalf("second call = %q, %v; want updated", got, err)
	}
	if len(f.comments) != 1 || f.comments[0].Body != marker+"second" {
		t.Errorf("expected exactly one comment with the new body, got %+v", f.comments)
	}
}

func TestUpsertIgnoresOtherComments(t *testing.T) {
	c, f, target := setup(t)
	f.comments = []comment{{ID: 1, Body: "looks good to me"}, {ID: 2, Body: "unrelated"}}
	f.nextID = 2

	if got, _ := c.UpsertComment(context.Background(), target, marker, marker+"x"); got != "created" {
		t.Errorf("got %q, want created", got)
	}
	if len(f.comments) != 3 || f.comments[0].Body != "looks good to me" {
		t.Errorf("other comments must be left alone: %+v", f.comments)
	}
}

func TestUpsertFindsMarkerOnLaterPage(t *testing.T) {
	c, f, target := setup(t)
	for i := 1; i <= 150; i++ { // 150 comments => marker on page 2
		f.comments = append(f.comments, comment{ID: int64(i), Body: "noise"})
	}
	f.comments[120].Body = marker + "old"
	f.nextID = 150

	got, err := c.UpsertComment(context.Background(), target, marker, marker+"new")
	if err != nil || got != "updated" {
		t.Fatalf("got %q, %v; want updated", got, err)
	}
	if f.comments[120].Body != marker+"new" || len(f.comments) != 150 {
		t.Error("should have edited the existing comment on page 2 and created nothing")
	}
}

func TestRequestHeaders(t *testing.T) {
	c, f, target := setup(t)
	c.UpsertComment(context.Background(), target, marker, marker)
	if f.headers.Get("Authorization") != "Bearer secret-token" {
		t.Errorf("Authorization header = %q", f.headers.Get("Authorization"))
	}
	if f.headers.Get("Accept") != "application/vnd.github+json" {
		t.Errorf("Accept header = %q", f.headers.Get("Accept"))
	}
}

func TestAPIErrorsArePropagated(t *testing.T) {
	c, f, target := setup(t)
	f.failWith = http.StatusForbidden

	_, err := c.UpsertComment(context.Background(), target, marker, marker)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !IsPermissionError(err) {
		t.Errorf("403 should count as a permission error: %v", err)
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Error("the token must never appear in error messages")
	}

	f.failWith = http.StatusInternalServerError
	_, err = c.UpsertComment(context.Background(), target, marker, marker)
	if err == nil || IsPermissionError(err) {
		t.Errorf("500 should be an error but not a permission error: %v", err)
	}
}
