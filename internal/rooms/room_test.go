package rooms

import (
	"errors"
	"testing"
)

func TestRoomRegistryCreateAndGet(t *testing.T) {
	registry := NewRoomRegistry()

	err := registry.Create("daily-sync", "alex")
	if err != nil {
		t.Fatalf("Create() error = %v, want nil", err)
	}

	room, err := registry.Get("daily-sync")
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}

	if room.ID != "daily-sync" || room.OwnerID != "alex" {
		t.Fatalf("Get() room = %#v, want room daily-sync owned by alex", room)
	}

	participants := room.Participants()
	if len(participants) != 1 || participants[0] != "alex" {
		t.Fatalf("Participants() = %v, want [alex]", participants)
	}
}

func TestRoomRegistryCreateValidation(t *testing.T) {
	tests := []struct {
		name    string
		roomID  string
		ownerID string
		wantErr error
	}{
		{name: "empty room ID", ownerID: "alex", wantErr: ErrInvalidRoomID},
		{name: "empty owner ID", roomID: "daily-sync", wantErr: ErrInvalidOwnerID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewRoomRegistry()
			err := registry.Create(tt.roomID, tt.ownerID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
		})
	}
}

func TestRoomRegistryRejectsDuplicateRoom(t *testing.T) {
	registry := NewRoomRegistry()
	if err := registry.Create("daily-sync", "alex"); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}

	err := registry.Create("daily-sync", "maria")
	if !errors.Is(err, ErrRoomAlreadyExists) {
		t.Fatalf("second Create() error = %v, want ErrRoomAlreadyExists", err)
	}
}

func TestRoomRegistryAddsParticipant(t *testing.T) {
	registry := NewRoomRegistry()
	_ = registry.Create("daily-sync", "alex")

	if err := registry.AddParticipant("daily-sync", "maria"); err != nil {
		t.Fatalf("AddParticipant() error = %v, want nil", err)
	}

	room, _ := registry.Get("daily-sync")
	got := room.Participants()
	if len(got) != 2 || got[0] != "alex" || got[1] != "maria" {
		t.Fatalf("Participants() = %v, want [alex maria]", got)
	}
}

func TestRoomRegistryAddParticipantValidation(t *testing.T) {
	tests := []struct {
		name    string
		roomID  string
		userID  string
		setup   func(*RoomRegistry)
		wantErr error
	}{
		{name: "unknown room", roomID: "missing", userID: "maria", wantErr: ErrRoomNotFound},
		{name: "empty participant", roomID: "daily-sync", setup: func(r *RoomRegistry) { _ = r.Create("daily-sync", "alex") }, wantErr: ErrInvalidParticipantID},
		{name: "duplicate participant", roomID: "daily-sync", userID: "alex", setup: func(r *RoomRegistry) { _ = r.Create("daily-sync", "alex") }, wantErr: ErrParticipantExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewRoomRegistry()
			if tt.setup != nil {
				tt.setup(registry)
			}

			err := registry.AddParticipant(tt.roomID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AddParticipant() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
		})
	}
}

func TestRoomRegistryRejectsParticipantWhenRoomIsFull(t *testing.T) {
	registry := NewRoomRegistry()
	_ = registry.Create("daily-sync", "owner")

	for _, participantID := range []string{"one", "two", "three", "four", "five", "six", "seven"} {
		if err := registry.AddParticipant("daily-sync", participantID); err != nil {
			t.Fatalf("AddParticipant(%q) error = %v, want nil", participantID, err)
		}
	}

	err := registry.AddParticipant("daily-sync", "eight")
	if !errors.Is(err, ErrRoomFull) {
		t.Fatalf("AddParticipant() error = %v, want ErrRoomFull", err)
	}
}

func TestRoomSnapshotsCannotMutateRegistryState(t *testing.T) {
	registry := NewRoomRegistry()
	_ = registry.Create("daily-sync", "alex")

	room, _ := registry.Get("daily-sync")
	participants := room.Participants()
	participants[0] = "changed-outside"

	roomAgain, _ := registry.Get("daily-sync")
	if got := roomAgain.Participants()[0]; got != "alex" {
		t.Fatalf("registry participant = %q, want alex", got)
	}
}
