package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Advocad/go-realtime-lab/internal/rooms"
)

func TestCreateRoom(t *testing.T) {
	var got struct {
		ID           string   `json:"id"`
		OwnerID      string   `json:"owner_id"`
		Participants []string `json:"participants"`
	}

	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	body := strings.NewReader(`{
       		"id": "daily-sync",
         	"owner_id": "alex"
    }`)

	req := httptest.NewRequest(http.MethodPost, "/rooms", body)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("rec code error = %v", rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("rec header get(Content-Type)")
	}

	err := json.NewDecoder(rec.Body).Decode(&got)

	if err != nil {
		t.Fatalf("rec body error = %v", err)
	}

	if got.ID != "daily-sync" {
		t.Errorf("response ID = %q, want daily-sync", got.ID)
	}

	if got.OwnerID != "alex" {
		t.Errorf("response OwnerID = %q, want alex", got.OwnerID)
	}

	if len(got.Participants) != 1 || got.Participants[0] != "alex" {
		t.Errorf("response Participants = %v, want [alex]", got.Participants)
	}

	room, err := registry.Get("daily-sync")

	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}

	if room.ID != "daily-sync" {
		t.Fatalf("Get() room = %#v, want room daily-sync", room)
	}

	if room.OwnerID != "alex" {
		t.Fatalf("Get() room = %#v, want room alex", room)
	}

	participants := room.Participants()
	if len(participants) != 1 || participants[0] != "alex" {
		t.Fatalf("room Participants = %v, want [alex]", participants)
	}
}

func TestCreateRoomRejectsMalformedJSON(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)
	body := strings.NewReader(`{"id":`)

	req := httptest.NewRequest(http.MethodPost, "/rooms", body)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	_, err := registry.Get("daily-sync")
	if !errors.Is(err, rooms.ErrRoomNotFound) {
		t.Fatalf("Get() error = %v, want ErrRoomNotFound", err)
	}
}

func TestUnknownRouteReturnsNotFound(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	req := httptest.NewRequest(
		http.MethodPost,
		"/unknown",
		strings.NewReader(`{"id":"daily-sync","owner_id":"alex"}`),
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	_, err := registry.Get("daily-sync")
	if !errors.Is(err, rooms.ErrRoomNotFound) {
		t.Fatalf("Get() error = %v, want ErrRoomNotFound", err)
	}
}

func TestCreateRoomValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "empty room ID",
			body: `{"id":"","owner_id":"alex"}`,
		},
		{
			name: "empty owner ID",
			body: `{"id":"daily-sync","owner_id":""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := rooms.NewRoomRegistry()
			handler := NewHandler(registry)

			req := httptest.NewRequest(
				http.MethodPost,
				"/rooms",
				strings.NewReader(tt.body),
			)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf(
					"status = %d, want %d",
					rec.Code,
					http.StatusBadRequest,
				)
			}
		})
	}
}

func TestCreateRoomRejectsDuplicate(t *testing.T) {
	registry := rooms.NewRoomRegistry()

	if err := registry.Create("daily-sync", "alex"); err != nil {
		t.Fatalf("setup Create() error = %v", err)
	}
	handler := NewHandler(registry)

	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms",
		strings.NewReader(`{"id":"daily-sync","owner_id":"aleksey"}`),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}
	room, err := registry.Get("daily-sync")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if room.OwnerID != "alex" {
		t.Fatalf("OwnerID = %q, want alex", room.OwnerID)
	}
}

func TestGetRoom(t *testing.T) {
	var got struct {
		ID           string   `json:"id"`
		OwnerID      string   `json:"owner_id"`
		Participants []string `json:"participants"`
	}
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	if err := registry.Create("daily-sync", "alex"); err != nil {
		t.Fatalf("setup Create() error = %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/rooms/daily-sync", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	err := json.NewDecoder(rec.Body).Decode(&got)

	if err != nil {
		t.Fatalf("rec body error = %v", err)
	}

	if got.ID != "daily-sync" {
		t.Errorf("response ID = %q, want daily-sync", got.ID)
	}

	if got.OwnerID != "alex" {
		t.Errorf("response OwnerID = %q, want alex", got.OwnerID)
	}

	if len(got.Participants) != 1 || got.Participants[0] != "alex" {
		t.Errorf("response Participants = %v, want [alex]", got.Participants)
	}
}

func TestUnsupportedMethodReturnsMethodNotAllowed(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)
	req := httptest.NewRequest(http.MethodDelete, "/rooms/daily-sync", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}
}
