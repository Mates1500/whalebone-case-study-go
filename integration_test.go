//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"whalebone-case-study/api-server/internal/user"
)

// TestStack drives the running compose stack (api + Postgres) over HTTP.
//
//	docker compose up --build -d
//	go test -tags=integration ./...
//	docker compose down -v
func TestStack(t *testing.T) {
	base := os.Getenv("API_BASE_URL")
	if base == "" {
		base = "http://localhost:8080"
	}
	if _, err := http.Get(base); err != nil {
		t.Skipf("stack not reachable at %s - start it with `docker compose up --build -d`: %v", base, err)
	}

	id := uuid.New()
	dateOfBirth := time.Date(1815, 12, 10, 0, 0, 0, 0, time.UTC)
	body, _ := json.Marshal(user.SaveRequest{
		ExternalID:  id,
		Name:        "Ada",
		Email:       "ada@example.com",
		DateOfBirth: &dateOfBirth,
	})

	response, err := http.Post(base+"/save", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /save: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("POST /save status = %d, want 201", response.StatusCode)
	}

	got, err := http.Get(base + "/" + id.String())
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", got.StatusCode)
	}
	var fetched user.Response
	if err := json.NewDecoder(got.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if fetched.ExternalID != id {
		t.Errorf("external_id = %s, want %s", fetched.ExternalID, id)
	}

	unknown, err := http.Get(base + "/" + uuid.New().String())
	if err != nil {
		t.Fatalf("GET unknown: %v", err)
	}
	unknown.Body.Close()
	if unknown.StatusCode != http.StatusNotFound {
		t.Fatalf("GET unknown status = %d, want 404", unknown.StatusCode)
	}
}
