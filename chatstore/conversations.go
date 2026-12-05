package chatstore

import (
	"context"
	"errors"

	common "github.com/99xiangqin/dating-shared/gen/dating/common/v1"
	"github.com/gocql/gocql"
	"google.golang.org/protobuf/proto"
)

func (s *Store) PutConversationHead(ctx context.Context, user string, message *common.ChatMessage) error {
	body, err := proto.Marshal(message)
	if err != nil {
		return err
	}
	// Replayed deliveries must never replace a newer conversation preview.
	return s.session.Query("INSERT INTO chat_conversation_heads (user_id, conversation_id, body) VALUES (?,?,?) USING TIMESTAMP ?",
		user, message.GetConversationId(), body, int64(message.GetSequence())).WithContext(ctx).Exec()
}

func (s *Store) ConversationHeads(ctx context.Context, user string) (map[string]*common.ChatMessage, error) {
	iter := s.session.Query("SELECT conversation_id, body FROM chat_conversation_heads WHERE user_id = ?", user).WithContext(ctx).PageSize(100).Iter()
	heads := make(map[string]*common.ChatMessage)
	var conversation string
	var body []byte
	for iter.Scan(&conversation, &body) {
		message := new(common.ChatMessage)
		if err := proto.Unmarshal(body, message); err != nil {
			iter.Close()
			return nil, err
		}
		heads[conversation] = message
	}
	return heads, iter.Close()
}

// MarkPeerDelivered records that the peer of sender received messages through seq.
func (s *Store) MarkPeerDelivered(ctx context.Context, sender, conversation string, seq uint64) error {
	return s.session.Query("INSERT INTO chat_peer_delivered (sender_id, conversation_id, last_delivered) VALUES (?,?,?) USING TIMESTAMP ?",
		sender, conversation, int64(seq), int64(seq)).WithContext(ctx).Exec()
}

func (s *Store) PeerDeliveries(ctx context.Context, sender string) (map[string]uint64, error) {
	iter := s.session.Query("SELECT conversation_id, last_delivered FROM chat_peer_delivered WHERE sender_id = ?", sender).WithContext(ctx).PageSize(100).Iter()
	cursors := make(map[string]uint64)
	var conversation string
	var seq int64
	for iter.Scan(&conversation, &seq) {
		cursors[conversation] = uint64(seq)
	}
	return cursors, iter.Close()
}

type ReadPosition struct {
	Own  uint64
	Peer uint64
}

func (s *Store) ReadPositions(ctx context.Context, user string) (map[string]ReadPosition, error) {
	iter := s.session.Query("SELECT conversation_id, perspective, read_sequence FROM chat_read_positions WHERE user_id = ?", user).WithContext(ctx).PageSize(100).Iter()
	positions := make(map[string]ReadPosition)
	var conversation, perspective string
	var seq int64
	for iter.Scan(&conversation, &perspective, &seq) {
		position := positions[conversation]
		if perspective == "own" {
			position.Own = uint64(seq)
		} else {
			position.Peer = uint64(seq)
		}
		positions[conversation] = position
	}
	return positions, iter.Close()
}

func (s *Store) ReadPosition(ctx context.Context, user, conversation string) (uint64, error) {
	var seq int64
	err := s.session.Query("SELECT read_sequence FROM chat_read_positions WHERE user_id = ? AND conversation_id = ? AND perspective = 'own'",
		user, conversation).WithContext(ctx).Scan(&seq)
	if errors.Is(err, gocql.ErrNotFound) {
		return 0, nil
	}
	return uint64(seq), err
}

func (s *Store) MarkRead(ctx context.Context, user, peer, conversation string, seq uint64) error {
	const save = "INSERT INTO chat_read_positions (user_id, conversation_id, perspective, read_sequence) VALUES (?,?,?,?) USING TIMESTAMP ?"
	batch := s.session.NewBatch(gocql.LoggedBatch).WithContext(ctx)
	batch.Query(save, user, conversation, "own", int64(seq), int64(seq))
	batch.Query(save, peer, conversation, "peer", int64(seq), int64(seq))
	return s.session.ExecuteBatch(batch)
}
