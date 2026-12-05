package chatstore

import (
	"bytes"
	"context"
	"errors"
	"math"

	common "github.com/99xiangqin/dating-shared/gen/dating/common/v1"
	"github.com/gocql/gocql"
	"google.golang.org/protobuf/proto"

	interaction "github.com/99xiangqin/dating-shared/gen/dating/interaction/v1"
)

var ErrSendConflict = errors.New("send identifier already used with another request")
var ErrConversationClosed = errors.New("conversation access requires refresh")

// AcceptedSend checks both retry identifiers without creating any acceptance
// state. This lookup allows an acknowledged send to be retried after a block.
func (s *Store) AcceptedSend(ctx context.Context, conversation, actor, request, client string, requestHash, clientHash []byte) (*interaction.ChatAccepted, error) {
	event, err := s.acceptance(ctx, conversation, "request:"+actor+":"+request, requestHash)
	if err != nil || event != nil {
		return event, err
	}
	event, err = s.acceptance(ctx, conversation, "client:"+actor+":"+client, clientHash)
	if err != nil || event == nil {
		return event, err
	}
	// Bind new retry keys to the same immutable acceptance. A concurrent
	// command using the retry key for a different message must conflict.
	body, err := proto.Marshal(event)
	if err != nil {
		return nil, err
	}
	requestKey := "request:" + actor + ":" + request
	applied, err := s.session.Query("INSERT INTO chat_acceptance (conversation_id, entry_key, request_hash, accepted_event) VALUES (?,?,?,?) IF NOT EXISTS",
		conversation, requestKey, requestHash, body).WithContext(ctx).MapScanCAS(make(map[string]any))
	if err != nil {
		return nil, err
	}
	if !applied {
		return s.acceptance(ctx, conversation, requestKey, requestHash)
	}
	return event, nil
}

func (s *Store) SendPublished(ctx context.Context, message *common.ChatMessage) (bool, error) {
	var key string
	err := s.session.Query("SELECT entry_key FROM chat_acceptance WHERE conversation_id = ? AND entry_key = ?",
		message.GetConversationId(), "published:"+message.GetMessageId()).WithContext(ctx).Scan(&key)
	if errors.Is(err, gocql.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) MarkSendPublished(ctx context.Context, message *common.ChatMessage) error {
	return s.session.Query("INSERT INTO chat_acceptance (conversation_id, entry_key) VALUES (?,?)",
		message.GetConversationId(), "published:"+message.GetMessageId()).WithContext(ctx).Exec()
}

func (s *Store) acceptance(ctx context.Context, conversation, key string, hash []byte) (*interaction.ChatAccepted, error) {
	var stored, body []byte
	err := s.session.Query("SELECT request_hash, accepted_event FROM chat_acceptance WHERE conversation_id = ? AND entry_key = ?", conversation, key).WithContext(ctx).Scan(&stored, &body)
	if errors.Is(err, gocql.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(stored, hash) {
		return nil, ErrSendConflict
	}
	event := new(interaction.ChatAccepted)
	if err := proto.Unmarshal(body, event); err != nil {
		return nil, err
	}
	return event, nil
}

// AcceptSend assigns a sequence and persists the immutable acceptance event in
// one single-partition conditional batch. Kafka can replay it after any crash.
func (s *Store) AcceptSend(ctx context.Context, event *interaction.ChatAccepted, request, client string, requestHash, clientHash []byte) (*interaction.ChatAccepted, error) {
	conversation, actor := event.Message.ConversationId, event.Message.SenderUserId
	requestKey, clientKey := "request:"+actor+":"+request, "client:"+actor+":"+client
	for ctx.Err() == nil {
		var previous int64
		var open bool
		err := s.session.Query("SELECT latest_sequence, access_open FROM chat_acceptance WHERE conversation_id = ? AND entry_key = 'head'", conversation).WithContext(ctx).Scan(&previous, &open)
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, ErrConversationClosed
		}
		if err != nil {
			return nil, err
		}
		if !open {
			return nil, ErrConversationClosed
		}
		if previous >= math.MaxInt64 {
			return nil, errors.New("chat sequence exhausted")
		}
		event.Message.Sequence = uint64(previous + 1)
		body, err := proto.Marshal(event)
		if err != nil {
			return nil, err
		}
		batch := s.session.NewBatch(gocql.LoggedBatch).WithContext(ctx)
		batch.Query("UPDATE chat_acceptance SET latest_sequence = ? WHERE conversation_id = ? AND entry_key = 'head' IF latest_sequence = ? AND access_open = TRUE",
			int64(event.Message.Sequence), conversation, previous)
		const save = "INSERT INTO chat_acceptance (conversation_id, entry_key, request_hash, accepted_event) VALUES (?, ?, ?, ?) IF NOT EXISTS"
		batch.Query(save, conversation, requestKey, requestHash, body)
		batch.Query(save, conversation, clientKey, clientHash, body)
		applied, iter, err := s.session.MapExecuteBatchCAS(batch, make(map[string]any))
		if iter != nil {
			if closeErr := iter.Close(); err == nil {
				err = closeErr
			}
		}
		if err != nil {
			return nil, err
		}
		if applied {
			return event, nil
		}
		existing, err := s.AcceptedSend(ctx, conversation, actor, request, client, requestHash, clientHash)
		if err != nil || existing != nil {
			return existing, err
		}
	}
	return nil, ctx.Err()
}
