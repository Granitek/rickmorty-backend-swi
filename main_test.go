package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCountCommonEpisodes(t *testing.T) {
	a := []string{"1", "2", "3"}
	b := []string{"2", "3", "4"}

	result := countCommonEpisodes(a, b)

	if result != 2 {
		t.Errorf("expected 2, got %d", result)
	}
}

// edge case
func TestCountCommonEpisodes_Empty(t *testing.T) {
	a := []string{}
	b := []string{"1"}

	result := countCommonEpisodes(a, b)

	if result != 0 {
		t.Errorf("expected 0, got %d", result)
	}
}

func TestSearchHandler_StatusOK(t *testing.T) {
	req := httptest.NewRequest("GET", "/search?term=rick&limit=2", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestSearchHandler_Limit(t *testing.T) {
	req := httptest.NewRequest("GET", "/search?term=rick&limit=1", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestSearchHandler_NoTerm(t *testing.T) {
	req := httptest.NewRequest("GET", "/search", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}