package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"webar.local/backend/progress/httpapi"
	"webar.local/backend/progress/postgres"
	"webar.local/backend/progress/usecase"
)

func TestPersistProgress(t *testing.T) {
	databaseURL := os.Getenv("PROGRESS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PROGRESS_TEST_DATABASE_URL for a migrated test database")
	}
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	player := playerID()
	other := playerID()
	defer func() {
		if _, err := pool.Exec(context.Background(), "DELETE FROM quest_progress WHERE user_id = $1::text::uuid", player); err != nil {
			t.Error(err)
		}
	}()

	handler := httpapi.New(usecase.New(postgres.New(pool)), pool.Ping)
	const progress = "/api/v1/progress"
	stations := []string{"power", "signal", "router", "memory", "core"}

	var requests sync.WaitGroup
	for _, station := range append(slices.Clone(stations), "power", "router") {
		requests.Go(func() {
			w := request(handler, http.MethodPut, progress+"/stations/"+station, player)
			if w.Code != http.StatusOK {
				t.Errorf("mark %s returned %d, body %s", station, w.Code, w.Body)
			}
		})
	}
	requests.Wait()

	if w := request(handler, http.MethodGet, progress, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("missing identity returned %d", w.Code)
	}
	if w := request(handler, http.MethodPut, progress+"/stations/unknown", player); w.Code != http.StatusBadRequest {
		t.Errorf("unknown station returned %d", w.Code)
	}
	checkCompleted(t, request(handler, http.MethodGet, progress, player), stations)
	checkCompleted(t, request(handler, http.MethodGet, progress, other), []string{})
	var count int
	err = pool.QueryRow(t.Context(), "SELECT cardinality(completed) FROM quest_progress WHERE user_id = $1::text::uuid", player).Scan(&count)
	if err != nil || count != len(stations) {
		t.Fatalf("stored array contains %d elements, want %d, query error %v", count, len(stations), err)
	}
	checkCompleted(t, request(handler, http.MethodDelete, progress, player), []string{})
	checkCompleted(t, request(handler, http.MethodGet, progress, player), []string{})
}

func playerID() string {
	key := make([]byte, 16)
	rand.Read(key)
	return fmt.Sprintf("%x-%x-%x-%x-%x", key[:4], key[4:6], key[6:8], key[8:10], key[10:])
}

func checkCompleted(t *testing.T, response *httptest.ResponseRecorder, expected []string) {
	t.Helper()
	var body struct {
		Completed []string `json:"completed"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || body.Completed == nil || !slices.Equal(body.Completed, expected) {
		t.Errorf("want 200 with %v, got %d with %s", expected, response.Code, response.Body)
	}
}

func request(handler http.Handler, method, path, player string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	if player != "" {
		request.Header.Set("X-User-ID", player)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
