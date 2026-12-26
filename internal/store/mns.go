package store

import (
	"database/sql"
	"errors"
	"time"
)

// MNSMessageSeen reports whether a queue message was already forwarded.
// Messages are never acknowledged or deleted, so MNS can deliver them again
// after the queue visibility timeout expires.
func (s *Store) MNSMessageSeen(queueKey, messageID string) (bool, error) {
	var one int
	err := s.DB.QueryRow(`SELECT 1 FROM mns_seen_messages WHERE queue_key=? AND message_id=?`, queueKey, messageID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// MarkMNSMessageSeen records a message after at least one notification
// channel accepted it.
func (s *Store) MarkMNSMessageSeen(queueKey, messageID string, at time.Time) error {
	_, err := s.DB.Exec(
		`INSERT INTO mns_seen_messages(queue_key, message_id, seen_at) VALUES(?,?,?)
		 ON CONFLICT(queue_key, message_id) DO UPDATE SET seen_at=excluded.seen_at`,
		queueKey, messageID, at.Unix(),
	)
	return err
}

// PruneMNSSeenMessages limits the dedupe cache. MNS's maximum message
// retention is fourteen days, so older message IDs can no longer reappear.
func (s *Store) PruneMNSSeenMessages(before time.Time) error {
	_, err := s.DB.Exec(`DELETE FROM mns_seen_messages WHERE seen_at < ?`, before.Unix())
	return err
}
