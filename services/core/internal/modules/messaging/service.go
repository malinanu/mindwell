package messaging

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

const maxMessageLen = 4000

var (
	ErrForbidden       = errors.New("forbidden: not a member of this room")
	ErrNotFound        = errors.New("room not found")
	ErrMessageTooLong  = errors.New("message exceeds 4000 characters")
	ErrRoomInactive    = errors.New("room is closed")
)

// Room represents a 24/7 encrypted care room between a client and practitioner.
type Room struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	Active         bool
	CreatedAt      time.Time
}

// MessageRecord stores an encrypted room message.
type MessageRecord struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	SenderID  uuid.UUID
	Kind      string
	BodyEnc   []byte
	Flagged   bool
	ReadBy    map[uuid.UUID]bool
	CreatedAt time.Time
}

// DecryptedMessage is the safe decrypted view for authorized room members.
type DecryptedMessage struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	SenderID  uuid.UUID
	Kind      string
	Body      string
	CreatedAt time.Time
}

// Service manages rooms, per-room encrypted messaging, unread counts, and async keyword scanning.
type Service struct {
	mu       sync.Mutex
	rooms    map[uuid.UUID]Room
	messages map[uuid.UUID][]MessageRecord
	cipher   *crypto.EnvelopeCipher
	safety   *safety.Service
	audit    *audit.Writer
	nowFunc  func() time.Time
}

// NewService constructs a messaging Service.
func NewService(cipher *crypto.EnvelopeCipher, safetySvc *safety.Service, auditWriter *audit.Writer) *Service {
	return &Service{
		rooms:    make(map[uuid.UUID]Room),
		messages: make(map[uuid.UUID][]MessageRecord),
		cipher:   cipher,
		safety:   safetySvc,
		audit:    auditWriter,
		nowFunc:  func() time.Time { return time.Now().UTC() },
	}
}

// CreateRoom creates an encrypted room with its own per-room DEK record class.
func (s *Service) CreateRoom(_ context.Context, clientID, practitionerID uuid.UUID) Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := Room{
		ID:             uuid.New(),
		ClientID:       clientID,
		PractitionerID: practitionerID,
		Active:         true,
		CreatedAt:      s.nowFunc(),
	}
	s.rooms[r.ID] = r
	return r
}

// DeactivateRoom closes a room when a client switches practitioners (MW-MAT-04).
func (s *Service) DeactivateRoom(_ context.Context, roomID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.rooms[roomID]; ok {
		r.Active = false
		s.rooms[roomID] = r
	}
}

// ListRooms returns rooms where the actor is a member.
func (s *Service) ListRooms(_ context.Context, actor authz.Actor) ([]Room, map[uuid.UUID]int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Room
	unreads := make(map[uuid.UUID]int)
	for _, r := range s.rooms {
		if (actor.ActiveRole == authz.RoleClient && r.ClientID == actor.UserID) ||
			(actor.ActiveRole == authz.RolePractitioner && r.PractitionerID == actor.UserID) {
			out = append(out, r)
			cnt := 0
			for _, m := range s.messages[r.ID] {
				if m.SenderID != actor.UserID && !m.ReadBy[actor.UserID] {
					cnt++
				}
			}
			unreads[r.ID] = cnt
		}
	}
	return out, unreads
}

// SendMessage encrypts a message with the room's DEK and runs keyword risk screening without logging text.
func (s *Service) SendMessage(ctx context.Context, actor authz.Actor, roomID uuid.UUID, kind, body, ipHash string) (DecryptedMessage, error) {
	if len([]rune(body)) > maxMessageLen {
		return DecryptedMessage{}, ErrMessageTooLong
	}
	if kind == "" {
		kind = "text"
	}

	s.mu.Lock()
	room, ok := s.rooms[roomID]
	s.mu.Unlock()
	if !ok {
		return DecryptedMessage{}, ErrNotFound
	}
	if !authz.CanReadMessages(actor, room.ClientID, room.PractitionerID, false) {
		s.recordAudit(ctx, actor, "messaging.send_denied", "room", roomID.String(), "non_member", ipHash)
		return DecryptedMessage{}, ErrForbidden
	}
	if !room.Active {
		return DecryptedMessage{}, ErrRoomInactive
	}

	enc, err := s.cipher.Encrypt(ctx, roomRecordClass(roomID), []byte(body))
	if err != nil {
		return DecryptedMessage{}, err
	}

	flagged := false
	if actor.ActiveRole == authz.RoleClient && s.safety != nil {
		if s.safety.MatchKeywords(ctx, "en", body) || s.safety.MatchKeywords(ctx, "si", body) || s.safety.MatchKeywords(ctx, "ta", body) {
			flagged = true
			_, _ = s.safety.RaiseFlag(ctx, actor, room.ClientID, "keyword", 2, "message_keyword_match", ipHash)
		}
	}

	now := s.nowFunc()
	rec := MessageRecord{
		ID:        uuid.New(),
		RoomID:    roomID,
		SenderID:  actor.UserID,
		Kind:      kind,
		BodyEnc:   enc,
		Flagged:   flagged,
		ReadBy:    map[uuid.UUID]bool{actor.UserID: true},
		CreatedAt: now,
	}

	s.mu.Lock()
	s.messages[roomID] = append(s.messages[roomID], rec)
	s.mu.Unlock()

	return DecryptedMessage{
		ID:        rec.ID,
		RoomID:    rec.RoomID,
		SenderID:  rec.SenderID,
		Kind:      rec.Kind,
		Body:      body,
		CreatedAt: rec.CreatedAt,
	}, nil
}

// ListMessages decrypts room messages for an authorized member and marks them read.
func (s *Service) ListMessages(ctx context.Context, actor authz.Actor, roomID uuid.UUID, ipHash string) ([]DecryptedMessage, error) {
	s.mu.Lock()
	room, ok := s.rooms[roomID]
	s.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}
	if !authz.CanReadMessages(actor, room.ClientID, room.PractitionerID, false) {
		s.recordAudit(ctx, actor, "messaging.read_denied", "room", roomID.String(), "non_member", ipHash)
		return nil, ErrForbidden
	}

	s.mu.Lock()
	recs := make([]MessageRecord, len(s.messages[roomID]))
	copy(recs, s.messages[roomID])
	for i := range s.messages[roomID] {
		s.messages[roomID][i].ReadBy[actor.UserID] = true
	}
	s.mu.Unlock()

	s.recordAudit(ctx, actor, "messaging.read", "room", roomID.String(), "", ipHash)
	out := make([]DecryptedMessage, 0, len(recs))
	for _, r := range recs {
		plain, err := s.cipher.Decrypt(ctx, roomRecordClass(roomID), r.BodyEnc)
		if err != nil {
			return nil, err
		}
		out = append(out, DecryptedMessage{
			ID:        r.ID,
			RoomID:    r.RoomID,
			SenderID:  r.SenderID,
			Kind:      r.Kind,
			Body:      string(plain),
			CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

func roomRecordClass(roomID uuid.UUID) string {
	return "room_" + roomID.String()
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actor.UserID,
		ActorRole: string(actor.ActiveRole),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}
