package chatstore

import (
	"context"
	"errors"

	"github.com/gocql/gocql"
)

type ConversationAccess struct {
	Open           bool
	Epoch          *string
	FirstUserID    string
	SecondUserID   string
	LegacySequence uint64
}

func (s *Store) ConversationAccess(ctx context.Context, conversation string) (ConversationAccess, error) {
	var access ConversationAccess
	var legacy int64
	err := s.session.Query("SELECT access_open, access_epoch, first_user_id, second_user_id, legacy_sequence FROM chat_acceptance WHERE conversation_id = ? AND entry_key = 'head'",
		conversation).WithContext(ctx).Scan(&access.Open, &access.Epoch, &access.FirstUserID, &access.SecondUserID, &legacy)
	if errors.Is(err, gocql.ErrNotFound) {
		return access, nil
	}
	access.LegacySequence = uint64(legacy)
	return access, err
}

// OpenConversationAccess is called under the SQL relationship's shared lock.
// Opening the gate and closing it on Block use Cassandra's serial consistency.
func (s *Store) OpenConversationAccess(ctx context.Context, conversation string, access ConversationAccess, newEpoch string) error {
	// Capture the gate version before the write. A timeout could result in the
	// update reaching Cassandra after the SQL lock has been released.
	gate, err := s.ConversationAccess(ctx, conversation)
	if err != nil || gate.Open {
		return err
	}
	applied, err := s.session.Query(`INSERT INTO chat_acceptance (conversation_id, entry_key, latest_sequence, access_open, access_epoch, first_user_id, second_user_id, legacy_sequence)
		VALUES (?, 'head', ?, TRUE, ?, ?, ?, ?) IF NOT EXISTS`,
		conversation, int64(access.LegacySequence), newEpoch, access.FirstUserID, access.SecondUserID, int64(access.LegacySequence)).WithContext(ctx).MapScanCAS(make(map[string]any))
	if err != nil || applied {
		return err
	}
	_, err = s.session.Query(`UPDATE chat_acceptance SET access_open = TRUE, access_epoch = ?, first_user_id = ?, second_user_id = ?, legacy_sequence = ?
		WHERE conversation_id = ? AND entry_key = 'head' IF access_epoch = ?`,
		newEpoch, access.FirstUserID, access.SecondUserID, int64(access.LegacySequence), conversation, gate.Epoch).WithContext(ctx).MapScanCAS(make(map[string]any))
	return err
}

// CloseConversationAccess runs before a block update commits. Failed SQL writes
// can leave the gate closed until the next authorized send refreshes it.
func (s *Store) CloseConversationAccess(ctx context.Context, conversation, epoch string, legacySequence uint64) error {
	applied, err := s.session.Query(`INSERT INTO chat_acceptance (conversation_id, entry_key, latest_sequence, access_open, access_epoch)
		VALUES (?, 'head', ?, FALSE, ?) IF NOT EXISTS`, conversation, int64(legacySequence), epoch).WithContext(ctx).MapScanCAS(make(map[string]any))
	if err != nil || applied {
		return err
	}
	_, err = s.session.Query(`UPDATE chat_acceptance SET access_open = FALSE, access_epoch = ?
		WHERE conversation_id = ? AND entry_key = 'head' IF EXISTS`, epoch, conversation).WithContext(ctx).MapScanCAS(make(map[string]any))
	return err
}
