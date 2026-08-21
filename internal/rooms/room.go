package rooms

import (
	"context"
	"errors"
	"slices"
	"sync"
)

const MaxParticipants = 8

var (
	ErrInvalidRoomID        = errors.New("room ID must not be empty")
	ErrInvalidOwnerID       = errors.New("owner ID must not be empty")
	ErrInvalidParticipantID = errors.New("participant ID must not be empty")
	ErrRoomAlreadyExists    = errors.New("room already exists")
	ErrRoomNotFound         = errors.New("room not found")
	ErrParticipantExists    = errors.New("participant already exists in room")
	ErrRoomFull             = errors.New("room is full")
)

type Room struct {
	ID           string
	OwnerID      string
	participants []string
}

// Participants returns a copy so callers cannot change room state directly.
func (r Room) Participants() []string {
	return append([]string(nil), r.participants...)
}

type RoomRegistry struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewRoomRegistry() *RoomRegistry {
	return &RoomRegistry{
		rooms: make(map[string]*Room),
	}
}

func (rr *RoomRegistry) Create(ctx context.Context, roomID, ownerID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	rr.mu.Lock()
	defer rr.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	if roomID == "" {
		return ErrInvalidRoomID
	}
	if ownerID == "" {
		return ErrInvalidOwnerID
	}

	if _, exists := rr.rooms[roomID]; exists {
		return ErrRoomAlreadyExists
	}

	rr.rooms[roomID] = &Room{
		ID:           roomID,
		OwnerID:      ownerID,
		participants: []string{ownerID},
	}
	return nil
}

func (rr *RoomRegistry) AddParticipant(ctx context.Context, roomID, participantID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rr.mu.Lock()
	defer rr.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	room, exists := rr.rooms[roomID]
	if !exists {
		return ErrRoomNotFound
	}

	if participantID == "" {
		return ErrInvalidParticipantID
	}

	if slices.Contains((room.participants), participantID) {
		return ErrParticipantExists
	}

	if len(room.participants) >= MaxParticipants {
		return ErrRoomFull
	}

	room.participants = append(room.participants, participantID)
	return nil
}

// Get returns a snapshot of a room, not a registry-owned room pointer.
func (rr *RoomRegistry) Get(ctx context.Context, roomID string) (Room, error) {
	if err := ctx.Err(); err != nil {
		return Room{}, err
	}
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	if err := ctx.Err(); err != nil {
		return Room{}, err
	}

	room, exists := rr.rooms[roomID]
	if !exists {
		return Room{}, ErrRoomNotFound
	}
	return Room{
		ID:           room.ID,
		OwnerID:      room.OwnerID,
		participants: append([]string(nil), room.participants...),
	}, nil
}
