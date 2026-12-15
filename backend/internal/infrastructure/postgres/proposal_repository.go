package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

// ProposalRepository stores Proposals.
type ProposalRepository struct {
	pool *pgxpool.Pool
}

// NewProposalRepository returns a repository of Proposals on pool.
func NewProposalRepository(pool *pgxpool.Pool) *ProposalRepository {
	return &ProposalRepository{pool: pool}
}

// proposalPayload is what the payload column holds.
type proposalPayload struct {
	TargetID    string
	Before      *entity.ProposedValues
	After       entity.ProposedValues
	Deletes     []entity.DeleteTarget
	NewCategory string
}

func payloadOf(p entity.Proposal) ([]byte, error) {
	return json.Marshal(proposalPayload{
		TargetID: p.TargetID, Before: p.Before, After: p.After, Deletes: p.Deletes, NewCategory: p.NewCategory,
	})
}

const proposalColumns = "id, conversation_id, entity, action, status, payload, created_at, resolved_at"

func scanProposal(row pgx.Row) (entity.Proposal, error) {
	var p entity.Proposal
	var payload []byte
	if err := row.Scan(&p.ID, &p.ConversationID, &p.Entity, &p.Action, &p.Status, &payload, &p.CreatedAt, &p.ResolvedAt); err != nil {
		return entity.Proposal{}, err
	}
	var held proposalPayload
	if err := json.Unmarshal(payload, &held); err != nil {
		return entity.Proposal{}, err
	}
	p.TargetID, p.Before, p.After = held.TargetID, held.Before, held.After
	p.Deletes, p.NewCategory = held.Deletes, held.NewCategory
	return p, nil
}

// Create inserts a pending Proposal. See proposal.Repository.
func (r *ProposalRepository) Create(ctx context.Context, userID string, p entity.Proposal) (entity.Proposal, error) {
	payload, err := payloadOf(p)
	if err != nil {
		return entity.Proposal{}, err
	}
	return scanProposal(r.pool.QueryRow(ctx, `INSERT INTO proposals (user_id, conversation_id, entity, action, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+proposalColumns,
		userID, p.ConversationID, p.Entity, p.Action, payload, p.CreatedAt))
}

// Resolve changes a Proposal and the records in one transaction. See proposal.Repository.
func (r *ProposalRepository) Resolve(ctx context.Context, userID, id string,
	change func(entity.Proposal, proposal.Records) (entity.Proposal, error),
) (entity.Proposal, bool, error) {
	var resolved entity.Proposal
	found := false
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// The lock makes a second request wait, and then see that it is resolved.
		current, err := scanProposal(tx.QueryRow(ctx,
			"SELECT "+proposalColumns+" FROM proposals WHERE id = $1 AND user_id = $2 FOR UPDATE", id, userID))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		resolved, err = change(current, proposal.Records{
			Expenses:       &ExpenseRepository{pool: tx},
			Categories:     &LabelRepository{pool: tx, table: "categories"},
			PaymentMethods: &LabelRepository{pool: tx, table: "payment_methods"},
			FixedCosts:     &FixedCostRepository{pool: tx},
			Incomes:        &IncomeRepository{pool: tx},
		})
		if err != nil {
			return err
		}
		payload, err := payloadOf(resolved)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE proposals SET status = $3, payload = $4, resolved_at = $5 WHERE id = $1 AND user_id = $2",
			id, userID, resolved.Status, payload, resolved.ResolvedAt)
		return err
	})
	if err != nil {
		return entity.Proposal{}, found, err
	}
	return resolved, found, nil
}

// Find returns one Proposal of a User. See proposal.Repository.
func (r *ProposalRepository) Find(ctx context.Context, userID, id string) (entity.Proposal, bool, error) {
	found, err := scanProposal(r.pool.QueryRow(ctx,
		"SELECT "+proposalColumns+" FROM proposals WHERE id = $1 AND user_id = $2", id, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Proposal{}, false, nil
	}
	return found, err == nil, err
}

// addProposals gives the messages the Proposals they show.
func (r *ConversationRepository) addProposals(ctx context.Context, userID string, messages []entity.Message) error {
	ids := make([]string, len(messages))
	at := make(map[string]int, len(messages))
	for i, m := range messages {
		ids[i], at[m.ID] = m.ID, i
	}
	rows, err := r.pool.Query(ctx, "SELECT message_id, "+proposalColumns+
		" FROM proposals WHERE message_id = ANY($1) AND user_id = $2 ORDER BY message_id, seq", ids, userID)
	if err != nil {
		return err
	}
	var messageID string
	_, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (struct{}, error) {
		p, err := scanProposal(prefixed{row: row, first: &messageID})
		if err == nil {
			messages[at[messageID]].Proposals = append(messages[at[messageID]].Proposals, p)
		}
		return struct{}{}, err
	})
	return err
}

// prefixed reads one more column in front of those a scan function asks for.
type prefixed struct {
	row   pgx.Row
	first any
}

func (p prefixed) Scan(into ...any) error { return p.row.Scan(append([]any{p.first}, into...)...) }
