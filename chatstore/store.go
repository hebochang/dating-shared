// Package chatstore persists replayable chat history and per-device inbox positions.
package chatstore

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	common "github.com/99xiangqin/dating-shared/gen/dating/common/v1"
	"github.com/gocql/gocql"
	"google.golang.org/protobuf/proto"
)

type Store struct{ session *gocql.Session }
type Delivery struct {
	Cursor  uint64
	Message *common.ChatMessage
}

func Open(ctx context.Context) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	hosts := strings.TrimSpace(os.Getenv("CHAT_CASSANDRA_HOSTS"))
	if hosts == "" {
		return nil, errors.New("CHAT_CASSANDRA_HOSTS is required")
	}
	cluster := gocql.NewCluster(strings.Split(hosts, ",")...)
	cluster.Keyspace = "dating_chat"
	cluster.Consistency = gocql.LocalQuorum
	cluster.SerialConsistency = gocql.LocalSerial
	cluster.ConnectTimeout = 5 * time.Second
	cluster.Timeout = 5 * time.Second
	if user := os.Getenv("CHAT_CASSANDRA_USER"); user != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{Username: user, Password: os.Getenv("CHAT_CASSANDRA_PASSWORD")}
	}
	if ca := os.Getenv("CHAT_CASSANDRA_CA"); ca != "" {
		cluster.SslOpts = &gocql.SslOptions{CaPath: ca, EnableHostVerification: true}
	}
	session, err := cluster.CreateSession()
	if err != nil {
		return nil, err
	}
	return &Store{session: session}, nil
}
func (s *Store) Close() { s.session.Close() }

// A bucket limits the number of rows in each data partition. The directory lets a
// sparse per-user cursor jump directly to the next non-empty bucket.
const bucketSize = 4096

type collection struct{ directory, rows, owner, seq string }

var history = collection{"message_buckets", "message_history", "conversation", "seq"}
var inbox = collection{"inbox_buckets", "inbox_deliveries", "owner", "cursor_id"}

func (s *Store) put(ctx context.Context, c collection, owner string, seq uint64, message *common.ChatMessage) error {
	if owner == "" || seq == 0 || seq > math.MaxInt64 {
		return errors.New("invalid chat record")
	}
	body, err := proto.Marshal(message)
	if err != nil {
		return err
	}
	bucket := int64(seq / bucketSize)
	query := fmt.Sprintf("INSERT INTO %s (%s,bucket,%s,body) VALUES (?,?,?,?)", c.rows, c.owner, c.seq)
	if err := s.session.Query(query, owner, bucket, int64(seq), body).WithContext(ctx).Exec(); err != nil {
		return err
	}
	query = fmt.Sprintf("INSERT INTO %s (%s,bucket) VALUES (?,?)", c.directory, c.owner)
	return s.session.Query(query, owner, bucket).WithContext(ctx).Exec()
}
func (s *Store) PutMessage(ctx context.Context, m *common.ChatMessage) error {
	return s.put(ctx, history, m.GetConversationId(), m.GetSequence(), m)
}
func (s *Store) PutDelivery(ctx context.Context, user string, cursor uint64, m *common.ChatMessage) error {
	return s.put(ctx, inbox, user, cursor, m)
}
func (s *Store) read(ctx context.Context, c collection, owner string, after uint64, limit int) ([]Delivery, error) {
	if limit <= 0 || limit > 1000 || after > math.MaxInt64 {
		return nil, errors.New("invalid chat page")
	}
	directory := fmt.Sprintf("SELECT bucket FROM %s WHERE %s=? AND bucket>=?", c.directory, c.owner)
	buckets := s.session.Query(directory, owner, int64(after/bucketSize)).WithContext(ctx).PageSize(32).Iter()
	var result []Delivery
	var bucket int64
	for len(result) < limit && buckets.Scan(&bucket) {
		selectRows := fmt.Sprintf("SELECT %s,body FROM %s WHERE %s=? AND bucket=? AND %s>? LIMIT ?", c.seq, c.rows, c.owner, c.seq)
		rows := s.session.Query(selectRows, owner, bucket, int64(after), limit-len(result)).WithContext(ctx).Iter()
		var seq int64
		var data []byte
		for rows.Scan(&seq, &data) {
			message := new(common.ChatMessage)
			if err := proto.Unmarshal(data, message); err != nil {
				rows.Close()
				buckets.Close()
				return nil, err
			}
			result = append(result, Delivery{uint64(seq), message})
		}
		if err := rows.Close(); err != nil {
			buckets.Close()
			return nil, err
		}
	}
	return result, buckets.Close()
}
func (s *Store) Deliveries(ctx context.Context, user string, after uint64, limit int) ([]Delivery, error) {
	return s.read(ctx, inbox, user, after, limit)
}
func (s *Store) Messages(ctx context.Context, conversation string, after uint64, limit int) ([]*common.ChatMessage, error) {
	rows, err := s.read(ctx, history, conversation, after, limit)
	if err != nil {
		return nil, err
	}
	result := make([]*common.ChatMessage, 0, len(rows))
	for _, row := range rows {
		result = append(result, row.Message)
	}
	return result, nil
}
func (s *Store) Acked(ctx context.Context, user, device string) (uint64, error) {
	var cursor int64
	err := s.session.Query("SELECT cursor_id FROM device_positions WHERE owner=? AND device=?", user, device).WithContext(ctx).Scan(&cursor)
	if errors.Is(err, gocql.ErrNotFound) {
		return 0, nil
	}
	return uint64(cursor), err
}
func (s *Store) Ack(ctx context.Context, user, device string, cursor uint64) error {
	if cursor > math.MaxInt64 {
		return errors.New("invalid delivery cursor")
	}
	// Timestamp equals the monotonic cursor, so a delayed acknowledgement cannot
	// rewind another connection's progress for this device.
	return s.session.Query("INSERT INTO device_positions (owner,device,cursor_id) VALUES (?,?,?) USING TIMESTAMP ?", user, device, int64(cursor), int64(cursor)).WithContext(ctx).Exec()
}
