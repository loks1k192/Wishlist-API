package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wishlist/api/internal/domain"
)

type ItemRepository struct {
	pool *pgxpool.Pool
}

func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{pool: pool}
}

// Create inserts a new item inside the given wishlist.
func (r *ItemRepository) Create(ctx context.Context, wishlistID uuid.UUID, title, description, productURL string, priority int) (*domain.WishlistItem, error) {
	const q = `
		INSERT INTO wishlist_items (wishlist_id, title, description, product_url, priority)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, wishlist_id, title, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at`
	var it domain.WishlistItem
	err := r.pool.QueryRow(ctx, q, wishlistID, title, description, productURL, priority).
		Scan(&it.ID, &it.WishlistID, &it.Title, &it.Description, &it.ProductURL, &it.Priority, &it.IsReserved, &it.ReservedAt, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert item: %w", err)
	}
	return &it, nil
}

// GetByID returns an item by id, without enforcing ownership.
func (r *ItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.WishlistItem, error) {
	const q = `
		SELECT id, wishlist_id, title, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at
		FROM wishlist_items
		WHERE id = $1`
	var it domain.WishlistItem
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&it.ID, &it.WishlistID, &it.Title, &it.Description, &it.ProductURL, &it.Priority, &it.IsReserved, &it.ReservedAt, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		if IsNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select item by id: %w", err)
	}
	return &it, nil
}

// ListByWishlist returns all items of a wishlist, sorted by priority desc then created_at asc.
// A higher `priority` value means a more-wanted gift.
func (r *ItemRepository) ListByWishlist(ctx context.Context, wishlistID uuid.UUID) ([]domain.WishlistItem, error) {
	const q = `
		SELECT id, wishlist_id, title, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at
		FROM wishlist_items
		WHERE wishlist_id = $1
		ORDER BY priority DESC, created_at ASC`
	rows, err := r.pool.Query(ctx, q, wishlistID)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var out []domain.WishlistItem
	for rows.Next() {
		var it domain.WishlistItem
		if err := rows.Scan(&it.ID, &it.WishlistID, &it.Title, &it.Description, &it.ProductURL, &it.Priority, &it.IsReserved, &it.ReservedAt, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan item row: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate item rows: %w", err)
	}
	return out, nil
}

// Update edits an item by id inside a specific wishlist (ownership must be checked by caller).
func (r *ItemRepository) Update(ctx context.Context, id, wishlistID uuid.UUID, title, description, productURL string, priority int) (*domain.WishlistItem, error) {
	const q = `
		UPDATE wishlist_items
		SET title = $3, description = $4, product_url = $5, priority = $6, updated_at = NOW()
		WHERE id = $1 AND wishlist_id = $2
		RETURNING id, wishlist_id, title, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at`
	var it domain.WishlistItem
	err := r.pool.QueryRow(ctx, q, id, wishlistID, title, description, productURL, priority).
		Scan(&it.ID, &it.WishlistID, &it.Title, &it.Description, &it.ProductURL, &it.Priority, &it.IsReserved, &it.ReservedAt, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		if IsNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("update item: %w", err)
	}
	return &it, nil
}

// Delete removes an item by id inside a specific wishlist.
func (r *ItemRepository) Delete(ctx context.Context, id, wishlistID uuid.UUID) error {
	const q = `DELETE FROM wishlist_items WHERE id = $1 AND wishlist_id = $2`
	tag, err := r.pool.Exec(ctx, q, id, wishlistID)
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Reserve atomically marks an item as reserved.
// It uses SELECT ... FOR UPDATE inside a transaction to avoid concurrent double-booking.
// Returns:
//   - domain.ErrNotFound        if item does not belong to wishlistID
//   - domain.ErrAlreadyReserved if item was already reserved
func (r *ItemRepository) Reserve(ctx context.Context, itemID, wishlistID uuid.UUID) (*domain.WishlistItem, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const lockQ = `
		SELECT is_reserved
		FROM wishlist_items
		WHERE id = $1 AND wishlist_id = $2
		FOR UPDATE`
	var isReserved bool
	if err := tx.QueryRow(ctx, lockQ, itemID, wishlistID).Scan(&isReserved); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("lock item: %w", err)
	}
	if isReserved {
		return nil, domain.ErrAlreadyReserved
	}

	const updQ = `
		UPDATE wishlist_items
		SET is_reserved = TRUE, reserved_at = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING id, wishlist_id, title, description, product_url, priority, is_reserved, reserved_at, created_at, updated_at`
	var it domain.WishlistItem
	if err := tx.QueryRow(ctx, updQ, itemID).
		Scan(&it.ID, &it.WishlistID, &it.Title, &it.Description, &it.ProductURL, &it.Priority, &it.IsReserved, &it.ReservedAt, &it.CreatedAt, &it.UpdatedAt); err != nil {
		return nil, fmt.Errorf("mark reserved: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return &it, nil
}
