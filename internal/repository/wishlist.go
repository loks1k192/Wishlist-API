package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wishlist/api/internal/domain"
)

type WishlistRepository struct {
	pool *pgxpool.Pool
}

func NewWishlistRepository(pool *pgxpool.Pool) *WishlistRepository {
	return &WishlistRepository{pool: pool}
}

// Create inserts a new wishlist. publicToken must be unique (caller generates it).
// Returns domain.ErrEmailAlreadyTaken on conflict of token (retried by caller).
func (r *WishlistRepository) Create(ctx context.Context, userID uuid.UUID, title, description string, eventDate *time.Time, publicToken string) (*domain.Wishlist, error) {
	const q = `
		INSERT INTO wishlists (user_id, title, description, event_date, public_token)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, title, description, event_date, public_token, created_at, updated_at`
	var w domain.Wishlist
	err := r.pool.QueryRow(ctx, q, userID, title, description, eventDate, publicToken).
		Scan(&w.ID, &w.UserID, &w.Title, &w.Description, &w.EventDate, &w.PublicToken, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if IsUniqueViolation(err) {
			// Let caller decide how to handle (e.g. regenerate token).
			return nil, domain.ErrDuplicate
		}
		return nil, fmt.Errorf("insert wishlist: %w", err)
	}
	return &w, nil
}

// GetByID returns the wishlist by id, regardless of owner.
func (r *WishlistRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Wishlist, error) {
	const q = `
		SELECT id, user_id, title, description, event_date, public_token, created_at, updated_at
		FROM wishlists
		WHERE id = $1`
	var w domain.Wishlist
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&w.ID, &w.UserID, &w.Title, &w.Description, &w.EventDate, &w.PublicToken, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if IsNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select wishlist by id: %w", err)
	}
	return &w, nil
}

// GetByToken returns a wishlist by its public token.
func (r *WishlistRepository) GetByToken(ctx context.Context, token string) (*domain.Wishlist, error) {
	const q = `
		SELECT id, user_id, title, description, event_date, public_token, created_at, updated_at
		FROM wishlists
		WHERE public_token = $1`
	var w domain.Wishlist
	err := r.pool.QueryRow(ctx, q, token).
		Scan(&w.ID, &w.UserID, &w.Title, &w.Description, &w.EventDate, &w.PublicToken, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if IsNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select wishlist by token: %w", err)
	}
	return &w, nil
}

// ListByUser returns all wishlists owned by userID, newest first.
func (r *WishlistRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Wishlist, error) {
	const q = `
		SELECT id, user_id, title, description, event_date, public_token, created_at, updated_at
		FROM wishlists
		WHERE user_id = $1
		ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	defer rows.Close()

	var out []domain.Wishlist
	for rows.Next() {
		var w domain.Wishlist
		if err := rows.Scan(&w.ID, &w.UserID, &w.Title, &w.Description, &w.EventDate, &w.PublicToken, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan wishlist row: %w", err)
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wishlist rows: %w", err)
	}
	return out, nil
}

// Update edits a wishlist, scoped to owner. Returns domain.ErrNotFound if no row matched.
func (r *WishlistRepository) Update(ctx context.Context, id, userID uuid.UUID, title, description string, eventDate *time.Time) (*domain.Wishlist, error) {
	const q = `
		UPDATE wishlists
		SET title = $3, description = $4, event_date = $5, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, title, description, event_date, public_token, created_at, updated_at`
	var w domain.Wishlist
	err := r.pool.QueryRow(ctx, q, id, userID, title, description, eventDate).
		Scan(&w.ID, &w.UserID, &w.Title, &w.Description, &w.EventDate, &w.PublicToken, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if IsNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("update wishlist: %w", err)
	}
	return &w, nil
}

// Delete removes a wishlist by id scoped to owner.
// Returns domain.ErrNotFound when nothing was deleted.
func (r *WishlistRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	const q = `DELETE FROM wishlists WHERE id = $1 AND user_id = $2`
	tag, err := r.pool.Exec(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("delete wishlist: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
