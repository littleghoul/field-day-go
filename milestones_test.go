package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavelanni/field-day-go/visitorstore"
)

func TestVisitorMilestonesUnavailable(t *testing.T) {
	server, err := NewServer(filepath.Join(t.TempDir(), "visitors.db"), "", "2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := server.store.Close(); err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		w := httptest.NewRecorder()
		server.newVisitorHandler(w, httptest.NewRequest(method, "/new", nil))
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "to go") {
			t.Errorf("%s: expected 500 without milestones, got %d", method, w.Code)
		}
	}
}

func TestVisitorMilestones(t *testing.T) {
	server, err := NewServer(filepath.Join(t.TempDir(), "visitors.db"), "", "2026")
	if err != nil {
		t.Fatal(err)
	}
	defer server.store.Close()

	count := 0
	for _, tc := range []struct {
		total    int
		method   string
		status   int
		messages []string
	}{
		{0, http.MethodGet, 200, []string{"114 to go", "96 to go"}},
		{113, http.MethodGet, 200, []string{"1 to go", "Reached", "19 to go"}},
		{114, http.MethodGet, 200, []string{"We reached the 2025 total!", "18 to go"}},
		{114, http.MethodPost, 400, []string{"We reached the 2025 total!", "18 to go"}},
		{142, http.MethodGet, 200, []string{"Reached"}},
	} {
		for count < tc.total {
			if err := server.store.SaveVisitor(visitorstore.Visitor{FirstName: "Test"}); err != nil {
				t.Fatal(err)
			}
			count++
		}
		w := httptest.NewRecorder()
		server.newVisitorHandler(w, httptest.NewRequest(tc.method, "/new", nil))
		if w.Code != tc.status {
			t.Fatalf("%s at %d: got %d", tc.method, count, w.Code)
		}
		body := w.Body.String()
		for _, msg := range tc.messages {
			if !strings.Contains(body, msg) {
				t.Errorf("%s at %d: missing %q", tc.method, count, msg)
			}
		}
		if count == 142 && (strings.Contains(body, "to go") || strings.Count(body, "Reached") != 5) {
			t.Error("all five milestones should be marked reached")
		}
	}
}
