package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Xausdorf/online-store/payment-service/internal/entity"
	"github.com/Xausdorf/online-store/payment-service/internal/repository"
	"github.com/lib/pq"
)

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) repository.PaymentRepository {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) CreateAccount(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (user_id, balance, updated_at)
		VALUES ($1, 0, NOW())
		ON CONFLICT (user_id) DO NOTHING
	`, userID)
	return err
}

func (r *PaymentRepo) GetBalance(ctx context.Context, userID int) (*entity.Account, error) {
	acc := &entity.Account{}
	err := r.db.QueryRowContext(ctx, `
		SELECT user_id, balance, updated_at FROM accounts WHERE user_id = $1
	`, userID).Scan(&acc.UserID, &acc.Balance, &acc.UpdatedAt)
	if err == sql.ErrNoRows {
		return &entity.Account{UserID: userID, Balance: 0}, nil
	}
	if err != nil {
		return nil, err
	}
	return acc, nil
}

func (r *PaymentRepo) Deposit(ctx context.Context, userID int, amount int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance + $1, updated_at = NOW() 
		WHERE user_id = $2
	`, amount, userID)
	return err
}

func (r *PaymentRepo) ProcessPayment(ctx context.Context, userID int, amount int64, createEvent func(status string) *entity.OutboxEvent) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE accounts 
		SET balance = balance - $1, updated_at = NOW() 
		WHERE user_id = $2 AND balance >= $1
	`, amount, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	status := "FAIL"
	if rowsAffected > 0 {
		status = "SUCCESS"
	}

	event := createEvent(status)
	_, err = tx.ExecContext(ctx, `
		INSERT INTO outbox (payload, topic, status, created_at)
		VALUES ($1, $2, 'PENDING', NOW())
	`, event.Payload, event.Topic)
	if err != nil {
		return fmt.Errorf("failed to insert outbox event: %w", err)
	}

	return tx.Commit()
}

func (r *PaymentRepo) GetPendingOutboxEvents(ctx context.Context, limit int) ([]*entity.OutboxEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, payload, topic, status, created_at
		FROM outbox
		WHERE status = 'PENDING'
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.OutboxEvent
	for rows.Next() {
		e := &entity.OutboxEvent{}
		if err := rows.Scan(&e.ID, &e.Payload, &e.Topic, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func (r *PaymentRepo) DeleteOutboxEvents(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	query := `DELETE FROM outbox WHERE id = ANY($1)`
	_, err := r.db.ExecContext(ctx, query, pq.Array(ids))
	return err
}
