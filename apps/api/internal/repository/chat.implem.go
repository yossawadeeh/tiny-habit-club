package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

type chatRepository struct {
	db       *repo.DB
	messages *repo.Repository[models.ChatMessage]
}

// NewChatRepository returns the Postgres-backed ChatRepository.
func NewChatRepository(db *repo.DB) ChatRepository {
	return &chatRepository{db: db, messages: repo.New[models.ChatMessage](db)}
}

func (r *chatRepository) LockClub(ctx context.Context, clubID uint) error {
	return lockClubRow(ctx, r.db, clubID)
}

func (r *chatRepository) FindByClientID(ctx context.Context, clubID, userID uint, clientMsgID string) (*models.ChatMessage, error) {
	m, err := r.messages.First(ctx, where("club_id = ? AND user_id = ? AND client_msg_id = ?", clubID, userID, clientMsgID))
	if err != nil {
		return nil, mapErr(err)
	}
	return m, nil
}

func (r *chatRepository) Append(ctx context.Context, m *models.ChatMessage) error {
	var seq int64
	res := r.db.Conn(ctx).Raw("UPDATE clubs SET chat_seq = chat_seq + 1 WHERE id = ? RETURNING chat_seq", m.ClubID).Scan(&seq)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrClubGone
	}
	m.Seq = seq
	return mapClubWriteErr(r.db.Conn(ctx).Create(m).Error)
}

func (r *chatRepository) LastSeq(ctx context.Context, clubID uint) (int64, error) {
	var seqs []int64
	if err := r.db.Conn(ctx).Raw("SELECT chat_seq FROM clubs WHERE id = ?", clubID).Scan(&seqs).Error; err != nil {
		return 0, err
	}
	if len(seqs) == 0 {
		return 0, ErrClubGone
	}
	return seqs[0], nil
}

// chatRow is one row of the message query: the message and its sender now.
type chatRow struct {
	Seq               int64
	ClientMsgID       string
	Body              string
	CreatedAt         time.Time
	UserID            uint
	SenderPublicID    string
	SenderDisplayName string
	SenderAvatarKey   *string
	SenderActive      bool
}

const chatSelect = "m.seq, m.client_msg_id, m.body, m.created_at, m.user_id, " +
	"u.public_id AS sender_public_id, u.display_name AS sender_display_name, u.avatar_key AS sender_avatar_key, " +
	"EXISTS (SELECT 1 FROM club_members cm WHERE cm.club_id = m.club_id AND cm.user_id = m.user_id " +
	"AND cm.left_at IS NULL) AS sender_active"

func (r *chatRepository) query(ctx context.Context, clubID uint) *gormDB {
	return r.db.Conn(ctx).Table("chat_messages m").Select(chatSelect).
		Joins("JOIN users u ON u.id = m.user_id").Where("m.club_id = ?", clubID)
}

func (r *chatRepository) After(ctx context.Context, clubID uint, seq int64, limit int) ([]composeModel.ChatMessageRow, error) {
	var rows []chatRow
	if err := r.query(ctx, clubID).Where("m.seq > ?", seq).Order("m.seq").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return chatRows(rows), nil
}

func (r *chatRepository) Before(ctx context.Context, clubID uint, before int64, limit int) ([]composeModel.ChatMessageRow, error) {
	q := r.query(ctx, clubID)
	if before > 0 {
		q = q.Where("m.seq < ?", before)
	}
	var rows []chatRow
	if err := q.Order("m.seq DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	// Newest first from the query; the page reads oldest first.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return chatRows(rows), nil
}

func chatRows(rows []chatRow) []composeModel.ChatMessageRow {
	out := make([]composeModel.ChatMessageRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, composeModel.ChatMessageRow{Seq: row.Seq, ClientMsgID: row.ClientMsgID, Body: row.Body,
			CreatedAt: row.CreatedAt, Sender: composeModel.ActivityActor{UserID: row.UserID,
				PublicID: row.SenderPublicID, DisplayName: row.SenderDisplayName, AvatarKey: row.SenderAvatarKey,
				Active: row.SenderActive}})
	}
	return out
}
