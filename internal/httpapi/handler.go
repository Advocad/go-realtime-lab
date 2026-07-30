package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Advocad/go-realtime-lab/internal/rooms"
)

type createRoomRequest struct {
	ID      string `json:"id"`
	OwnerID string `json:"owner_id"`
}

type roomResponse struct {
	ID           string   `json:"id"`
	OwnerID      string   `json:"owner_id"`
	Participants []string `json:"participants"`
}

type handler struct {
	registry *rooms.RoomRegistry
}

type addParticipantRequest struct {
	ParticipantID string `json:"participant_id"`
}

func (h *handler) createRoom(w http.ResponseWriter, r *http.Request) {
	var request createRoomRequest

	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	err = h.registry.Create(request.ID, request.OwnerID)

	if err != nil {
		http.Error(w, "Create room error", http.StatusBadRequest)
		return
	}

	room, err := h.registry.Get(request.ID)

	if err != nil {
		http.Error(w, "failed to get room", http.StatusInternalServerError)
		return

	}

	response := roomResponse{
		ID:           room.ID,
		OwnerID:      room.OwnerID,
		Participants: room.Participants(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}

func (h *handler) getRoom(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("id")

	room, err := h.registry.Get(roomID)

	if errors.Is(err, rooms.ErrRoomNotFound) {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "failed to get room", http.StatusInternalServerError)
		return
	}

	response := roomResponse{
		ID:           room.ID,
		OwnerID:      room.OwnerID,
		Participants: room.Participants(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}

}

func (h *handler) addParticipant(w http.ResponseWriter, r *http.Request) {
	var request addParticipantRequest
	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	roomID := r.PathValue("id")

	err = h.registry.AddParticipant(roomID, request.ParticipantID)

	if errors.Is(err, rooms.ErrRoomNotFound) {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "add participant error", http.StatusBadRequest)
		return
	}

	room, err := h.registry.Get(roomID)

	if errors.Is(err, rooms.ErrRoomNotFound) {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "failed to get room", http.StatusInternalServerError)
		return
	}

	response := roomResponse{
		ID:           room.ID,
		OwnerID:      room.OwnerID,
		Participants: room.Participants(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}

func NewHandler(registry *rooms.RoomRegistry) http.Handler {
	h := &handler{
		registry: registry,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /rooms", h.createRoom)
	mux.HandleFunc("GET /rooms/{id}", h.getRoom)
	mux.HandleFunc(
		"POST /rooms/{id}/participants",
		h.addParticipant,
	)

	return mux
}
