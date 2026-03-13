package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestHomehandle checks if the homepage loads correctly
func TestHomehandle(t *testing.T) {
os.Setenv("TEMPLATES_DIR", "../frontend/templates/")
	// Move test execution to project root so templates can be found
	err := os.Chdir("..")
	if err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

appData = &AppData{
    Artists: []Artist{
        {
            ID:   1,
            Name: "Test Artist",
        },
    },
    Locations: []Location{},
    Dates:     []Date{},
    Relations: []Relation{},
    ArtistMap: make(map[int]*ArtistDetail),
}

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Homehandle)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 but got %d", rr.Code)
	}
}

// TestHomehandle404 checks if non-existing routes return 404
func TestHomehandle404(t *testing.T) {

	err := os.Chdir("..")
	if err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

 appData = &AppData{
        Artists:   []Artist{},
        Locations: []Location{},
        Dates:     []Date{},
        Relations: []Relation{},
        ArtistMap: make(map[int]*ArtistDetail),
}

	req, err := http.NewRequest("GET", "/unknown", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Homehandle)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404 but got %d", rr.Code)
	}
}