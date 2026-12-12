package postgres

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// ConversationRepository stores Conversations and their messages.
type ConversationRepository struct {
	pool *pgxpool.Pool
}

// NewConversationRepository returns a repository of Conversations on pool.
func NewConversationRepository(pool *pgxpool.Pool) *ConversationRepository {
	return &ConversationRepository{pool: pool}
}

const conversationColumns = "id, title, created_at, updated_at"

func scanConversation(row pgx.Row) (entity.Conversation, error) {
	var c entity.Conversation
	return c, row.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
}

// one maps no row to "not found".
func one(c entity.Conversation, err error) (entity.Conversation, bool, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Conversation{}, false, nil
	}
	if err != nil {
		return entity.Conversation{}, false, err
	}
	return c, true, nil
}

// List returns a page of a User's Conversations. See chat.Repository.
func (r *ConversationRepository) List(ctx context.Context, userID string, offset, limit int) ([]entity.Conversation, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM conversations WHERE user_id = $1", userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "SELECT "+conversationColumns+
		" FROM conversations WHERE user_id = $1 ORDER BY updated_at DESC, id LIMIT $2 OFFSET $3", userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.Conversation, error) {
		return scanConversation(row)
	})
	return found, total, err
}

// Find returns one Conversation of a User. See chat.Repository.
func (r *ConversationRepository) Find(ctx context.Context, userID, id string) (entity.Conversation, bool, error) {
	return one(scanConversation(r.pool.QueryRow(ctx,
		"SELECT "+conversationColumns+" FROM conversations WHERE id = $1 AND user_id = $2", id, userID)))
}

// Create inserts an empty Conversation. See chat.Repository.
func (r *ConversationRepository) Create(ctx context.Context, userID string, at time.Time) (entity.Conversation, error) {
	return scanConversation(r.pool.QueryRow(ctx,
		"INSERT INTO conversations (user_id, created_at, updated_at) VALUES ($1, $2, $2) RETURNING "+conversationColumns,
		userID, at))
}

// Rename changes a title. See chat.Repository.
func (r *ConversationRepository) Rename(ctx context.Context, userID, id, title string) (entity.Conversation, bool, error) {
	return one(scanConversation(r.pool.QueryRow(ctx,
		"UPDATE conversations SET title = $3 WHERE id = $1 AND user_id = $2 RETURNING "+conversationColumns,
		id, userID, title)))
}

// Delete removes a Conversation; its messages go with it. See chat.Repository.
func (r *ConversationRepository) Delete(ctx context.Context, userID, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, "DELETE FROM conversations WHERE id = $1 AND user_id = $2", id, userID)
	return tag.RowsAffected() > 0, err
}

const messagesOf = ` FROM messages m JOIN conversations c ON c.id = m.conversation_id
	WHERE c.id = $1 AND c.user_id = $2`

func scanMessage(row pgx.CollectableRow) (entity.Message, error) {
	var m entity.Message
	return m, row.Scan(&m.ID, &m.Role, &m.Content, &m.CreatedAt)
}

// Messages returns a page of a Conversation, oldest first. See chat.Repository.
func (r *ConversationRepository) Messages(ctx context.Context, userID, id string, offset, limit int) ([]entity.Message, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*)"+messagesOf, id, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "SELECT m.id, m.role, m.content, m.created_at"+messagesOf+
		" ORDER BY m.seq LIMIT $3 OFFSET $4", id, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	found, err := pgx.CollectRows(rows, scanMessage)
	return found, total, err
}

// Recent returns the last messages, oldest first. See chat.Repository.
func (r *ConversationRepository) Recent(ctx context.Context, userID, id string, limit int) ([]entity.Message, error) {
	rows, err := r.pool.Query(ctx, "SELECT m.id, m.role, m.content, m.created_at"+messagesOf+
		" ORDER BY m.seq DESC LIMIT $3", id, userID, limit)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, scanMessage)
	slices.Reverse(found)
	return found, err
}

// Add stores a message. See chat.Repository.
func (r *ConversationRepository) Add(ctx context.Context, userID, id string, message entity.Message, title string) (string, entity.Conversation, bool, error) {
	var messageID string
	var conversation entity.Conversation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		// The update locks the row, so the message cannot outlive a concurrent delete.
		conversation, err = scanConversation(tx.QueryRow(ctx, `UPDATE conversations
			SET updated_at = $3, title = CASE WHEN title = '' THEN $4 ELSE title END
			WHERE id = $1 AND user_id = $2 RETURNING `+conversationColumns, id, userID, message.CreatedAt, title))
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			"INSERT INTO messages (conversation_id, role, content, created_at) VALUES ($1, $2, $3, $4) RETURNING id",
			id, message.Role, message.Content, message.CreatedAt).Scan(&messageID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", entity.Conversation{}, false, nil
	}
	if err != nil {
		return "", entity.Conversation{}, false, err
	}
	return messageID, conversation, true, nil
}
