package chatstore

import (
	"context"
	"errors"
	common "github.com/99xiangqin/dating-shared/gen/dating/common/v1"
	"github.com/gocql/gocql"
	"google.golang.org/protobuf/proto"
)

func (s *Store) Latest(ctx context.Context, conversation string) (*common.ChatMessage, error) {
	var bucket int64
	err := s.session.Query("SELECT bucket FROM message_buckets WHERE conversation=? ORDER BY bucket DESC LIMIT 1", conversation).WithContext(ctx).Scan(&bucket)
	if errors.Is(err, gocql.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var data []byte
	err = s.session.Query("SELECT body FROM message_history WHERE conversation=? AND bucket=? ORDER BY seq DESC LIMIT 1", conversation, bucket).WithContext(ctx).Scan(&data)
	if err != nil {
		return nil, err
	}
	message := new(common.ChatMessage)
	if err := proto.Unmarshal(data, message); err != nil {
		return nil, err
	}
	return message, nil
}
