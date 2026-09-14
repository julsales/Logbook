package ai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemoveModel_rejectsUnknownID(t *testing.T) {
	t.Parallel()

	srv := newTagsServer(nil)
	t.Cleanup(srv.Close)

	p := &Puller{Host: "127.0.0.1:11434", HTTPClient: srv.Client(), TagsURL: srv.URL + "/api/tags"}
	err := p.RemoveModel(context.Background(), "phi3:mini")
	if !errors.Is(err, ErrUnknownModel) {
		t.Fatalf("RemoveModel() = %v, want ErrUnknownModel", err)
	}
}

func TestRemoveModel_deletesAllowlistedModel(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	model := AllowedChatModels()[0]
	p := &Puller{Host: "127.0.0.1:11434", HTTPClient: srv.Client(), TagsURL: srv.URL + "/api/tags"}
	if err := p.RemoveModel(context.Background(), model); err != nil {
		t.Fatalf("RemoveModel() = %v, want nil", err)
	}
	if gotMethod != http.MethodDelete {
		t.Fatalf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/delete" {
		t.Fatalf("path = %q, want /api/delete", gotPath)
	}
	if !strings.Contains(gotBody, model) {
		t.Fatalf("body = %q, want it to name %q", gotBody, model)
	}
}

func TestRemoveModel_missingModelIsNotAnError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "model not found", http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	p := &Puller{Host: "127.0.0.1:11434", HTTPClient: srv.Client(), TagsURL: srv.URL + "/api/tags"}
	if err := p.RemoveModel(context.Background(), AllowedChatModels()[0]); err != nil {
		t.Fatalf("RemoveModel() = %v, want nil for an already missing model", err)
	}
}

func TestRemoveModel_reportsServerFailure(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	p := &Puller{Host: "127.0.0.1:11434", HTTPClient: srv.Client(), TagsURL: srv.URL + "/api/tags"}
	if err := p.RemoveModel(context.Background(), AllowedChatModels()[0]); err == nil {
		t.Fatal("RemoveModel() = nil, want an error for a 500 response")
	}
}

func TestRemoveModel_rejectsWildcardHost(t *testing.T) {
	t.Parallel()

	p := &Puller{Host: "0.0.0.0:11434"}
	if err := p.RemoveModel(context.Background(), AllowedChatModels()[0]); !errors.Is(err, ErrWildcardBind) {
		t.Fatalf("RemoveModel() = %v, want ErrWildcardBind", err)
	}
}
