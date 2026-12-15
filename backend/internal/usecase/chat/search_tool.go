package chat

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Matches given to the model per call. An excerpt is long, so fewer than of the other items.
const matchPageSize = 20

type listedMatch struct {
	Conversation string `json:"conversation"`
	Role         string `json:"role"`
	Date         string `json:"date"`
	Excerpt      string `json:"excerpt"`
}

// searchConversations searches the past Conversations, not the one being replied to: its
// question would match itself. The model sees only the last historyMessages of that one.
func (s *Service) searchConversations(ctx context.Context, userID, currentID, raw string) (any, error) {
	var args struct {
		Text string
		Page int
	}
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	wanted := strings.TrimSpace(args.Text)
	if wanted == "" {
		return nil, fmt.Errorf("%w: give the text to search for", errBadArguments)
	}
	page := max(args.Page, 1)
	found, total, err := s.conversations.Search(ctx, userID, currentID, wanted, (page-1)*matchPageSize, matchPageSize)
	if err != nil {
		return nil, fmt.Errorf("search conversations: %w", err)
	}
	listed := make([]listedMatch, len(found))
	for i, m := range found {
		listed[i] = listedMatch{
			Conversation: m.Title, Role: m.Role, Excerpt: m.Excerpt,
			Date: m.SentAt.In(s.clock.Location()).Format(time.DateOnly),
		}
	}
	return listing("matches", listed, page, total), nil
}
