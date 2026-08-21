package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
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

	room, err := registry.Get(context.Background(), "daily-sync")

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

	_, err := registry.Get(context.Background(), "daily-sync")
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

	_, err := registry.Get(context.Background(), "daily-sync")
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

	if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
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
	room, err := registry.Get(context.Background(), "daily-sync")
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

	if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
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

func TestAddParticipant(t *testing.T) {
	var got struct {
		ID           string   `json:"id"`
		OwnerID      string   `json:"owner_id"`
		Participants []string `json:"participants"`
	}
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
		t.Fatalf("setup Create() error = %v", err)
	}
	body := strings.NewReader(`{"participant_id":"maria"}`)

	req := httptest.NewRequest(http.MethodPost, "/rooms/daily-sync/participants", body)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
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

	if len(got.Participants) != 2 || got.Participants[0] != "alex" || got.Participants[1] != "maria" {
		t.Errorf("response Participants = %v, want [alex maria]", got.Participants)
	}

	room, err := registry.Get(context.Background(), "daily-sync")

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
	if len(participants) != 2 ||
		participants[0] != "alex" ||
		participants[1] != "maria" {
		t.Fatalf(
			"stored Participants = %v, want [alex maria]",
			participants,
		)
	}
}

func TestAddParticipantRoomNotFound(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)
	body := strings.NewReader(`{"participant_id":"maria"}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/missing/participants",
		body,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusNotFound,
		)
	}
}

func TestAddParticipantRejectsMalformedJSON(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
		t.Fatalf("setup Create() error = %v", err)
	}
	body := strings.NewReader(`{"participant_id": }`)

	req := httptest.NewRequest(http.MethodPost, "/rooms/daily-sync/participants", body)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	room, err := registry.Get(context.Background(), "daily-sync")

	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}

	participants := room.Participants()
	if len(participants) != 1 ||
		participants[0] != "alex" {
		t.Fatalf(
			"stored Participants = %v, want [alex]",
			participants,
		)
	}
}

func TestAddParticipantValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "empty participant ID",
			body: `{"participant_id":""}`,
		},
		{
			name: "duplicate participant",
			body: `{"participant_id":"alex"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := rooms.NewRoomRegistry()

			if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
				t.Fatalf("setup Create() error = %v", err)
			}

			handler := NewHandler(registry)
			body := strings.NewReader(test.body)

			req := httptest.NewRequest(
				http.MethodPost,
				"/rooms/daily-sync/participants",
				body,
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

			room, err := registry.Get(context.Background(), "daily-sync")

			if err != nil {
				t.Fatalf("Get() error = %v, want nil", err)
			}

			participants := room.Participants()
			if len(participants) != 1 ||
				participants[0] != "alex" {
				t.Fatalf(
					"stored Participants = %v, want [alex]",
					participants,
				)
			}
		})
	}
}

func TestAddParticipantRejectsFullRoom(t *testing.T) {
	participantIDs := []string{
		"user-2",
		"user-3",
		"user-4",
		"user-5",
		"user-6",
		"user-7",
		"user-8",
	}

	registry := rooms.NewRoomRegistry()

	if err := registry.Create(context.Background(), "daily-sync", "alex"); err != nil {
		t.Fatalf("setup Create() error = %v", err)
	}

	for _, participantID := range participantIDs {
		if err := registry.AddParticipant(context.Background(), "daily-sync", participantID); err != nil {
			t.Fatalf(
				"setup AddParticipant(%q) error = %v",
				participantID,
				err,
			)
		}
	}
	handler := NewHandler(registry)
	body := strings.NewReader(`{"participant_id":"maria"}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/daily-sync/participants",
		body,
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	room, err := registry.Get(context.Background(), "daily-sync")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	participants := room.Participants()

	if len(participants) != rooms.MaxParticipants {
		t.Fatalf(
			"participant count = %d, want %d",
			len(participants),
			rooms.MaxParticipants,
		)
	}

	if slices.Contains(participants, "maria") {
		t.Fatalf(
			"Participants = %v, must not contain maria",
			participants,
		)
	}
}

func TestCreateRoomHonorsCanceledRequestContext(t *testing.T) {
	registry := rooms.NewRoomRegistry()
	handler := NewHandler(registry)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	body := strings.NewReader(
		`{"id":"daily-sync","owner_id":"alex"}`,
	)
	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms",
		body,
	)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	_, err := registry.Get(
		context.Background(),
		"daily-sync",
	)
	if !errors.Is(err, rooms.ErrRoomNotFound) {
		t.Fatalf(
			"Get() error = %v, want ErrRoomNotFound",
			err,
		)
	}
}
