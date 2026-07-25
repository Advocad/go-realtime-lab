package httpapi

import (
	"encoding/json"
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

func NewHandler(registry *rooms.RoomRegistry) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/rooms" {
			http.NotFound(w, r)
			return
		}
		var request createRoomRequest

		err := json.NewDecoder(r.Body).Decode(&request)

		if err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		err = registry.Create(request.ID, request.OwnerID)

		if err != nil {
			http.Error(w, "Create room error", http.StatusBadRequest)
			return
		}

		room, err := registry.Get(request.ID)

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
	})
}
