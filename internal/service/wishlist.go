package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wishlist/api/internal/domain"
)

// WishlistService contains the wishlist + item owner-facing business logic.
// All operations enforce that only the owner can read or mutate a wishlist.
type WishlistService struct {
	wishlists WishlistRepository
	items     ItemRepository
}

func NewWishlistService(wishlists WishlistRepository, items ItemRepository) *WishlistService {
	return &WishlistService{wishlists: wishlists, items: items}
}

// CreateWishlistInput is the validated input for creating a wishlist.
type CreateWishlistInput struct {
	Title       string
	Description string
	EventDate   *time.Time
}

// UpdateWishlistInput is the validated input for updating a wishlist.
type UpdateWishlistInput struct {
	Title       string
	Description string
	EventDate   *time.Time
}

// CreateItemInput is the validated input for creating an item.
type CreateItemInput struct {
	Title       string
	Description string
	ProductURL  string
	Priority    int
}

// UpdateItemInput is the validated input for updating an item.
type UpdateItemInput struct {
	Title       string
	Description string
	ProductURL  string
	Priority    int
}

// Create produces a new wishlist for the given user. It retries token generation
// on the astronomically unlikely collision of the public token.
func (s *WishlistService) Create(ctx context.Context, userID uuid.UUID, in CreateWishlistInput) (*domain.Wishlist, error) {
	const maxAttempts = 3
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		token, err := generatePublicToken()
		if err != nil {
			return nil, fmt.Errorf("generate token: %w", err)
		}
		wl, err := s.wishlists.Create(ctx, userID, in.Title, in.Description, in.EventDate, token)
		if err == nil {
			return wl, nil
		}
		if errors.Is(err, domain.ErrDuplicate) {
			lastErr = err
			continue
		}
		return nil, err
	}
	return nil, fmt.Errorf("create wishlist: exhausted token attempts: %w", lastErr)
}

// List returns all wishlists owned by the given user.
func (s *WishlistService) List(ctx context.Context, userID uuid.UUID) ([]domain.Wishlist, error) {
	return s.wishlists.ListByUser(ctx, userID)
}

// WishlistWithItems is an aggregate returned when owner views their wishlist.
type WishlistWithItems struct {
	Wishlist *domain.Wishlist
	Items    []domain.WishlistItem
}

// Get returns an owner-view aggregate for the wishlist.
// The items returned here DO NOT expose booking status: we hide it from the owner
// so the surprise is preserved (a standard wishlist UX).
func (s *WishlistService) Get(ctx context.Context, userID, wishlistID uuid.UUID) (*WishlistWithItems, error) {
	wl, err := s.wishlists.GetByID(ctx, wishlistID)
	if err != nil {
		return nil, err
	}
	if wl.UserID != userID {
		return nil, domain.ErrNotFound // hide existence from non-owners
	}
	items, err := s.items.ListByWishlist(ctx, wishlistID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].IsReserved = false
		items[i].ReservedAt = nil
	}
	return &WishlistWithItems{Wishlist: wl, Items: items}, nil
}

// Update edits a wishlist. Only the owner can update.
func (s *WishlistService) Update(ctx context.Context, userID, wishlistID uuid.UUID, in UpdateWishlistInput) (*domain.Wishlist, error) {
	return s.wishlists.Update(ctx, wishlistID, userID, in.Title, in.Description, in.EventDate)
}

// Delete removes a wishlist. Only the owner can delete. Items are removed by cascade.
func (s *WishlistService) Delete(ctx context.Context, userID, wishlistID uuid.UUID) error {
	return s.wishlists.Delete(ctx, wishlistID, userID)
}

// --- Items (owner-scoped) ---

// CreateItem adds an item to a wishlist after verifying ownership.
func (s *WishlistService) CreateItem(ctx context.Context, userID, wishlistID uuid.UUID, in CreateItemInput) (*domain.WishlistItem, error) {
	if err := s.assertOwner(ctx, userID, wishlistID); err != nil {
		return nil, err
	}
	return s.items.Create(ctx, wishlistID, in.Title, in.Description, in.ProductURL, in.Priority)
}

// UpdateItem edits an item after verifying ownership of its wishlist.
func (s *WishlistService) UpdateItem(ctx context.Context, userID, wishlistID, itemID uuid.UUID, in UpdateItemInput) (*domain.WishlistItem, error) {
	if err := s.assertOwner(ctx, userID, wishlistID); err != nil {
		return nil, err
	}
	return s.items.Update(ctx, itemID, wishlistID, in.Title, in.Description, in.ProductURL, in.Priority)
}

// DeleteItem removes an item after verifying ownership of its wishlist.
func (s *WishlistService) DeleteItem(ctx context.Context, userID, wishlistID, itemID uuid.UUID) error {
	if err := s.assertOwner(ctx, userID, wishlistID); err != nil {
		return err
	}
	return s.items.Delete(ctx, itemID, wishlistID)
}

// assertOwner loads the wishlist and checks ownership. Returns domain.ErrNotFound
// for either "missing" or "not yours" to avoid leaking existence.
func (s *WishlistService) assertOwner(ctx context.Context, userID, wishlistID uuid.UUID) error {
	wl, err := s.wishlists.GetByID(ctx, wishlistID)
	if err != nil {
		return err
	}
	if wl.UserID != userID {
		return domain.ErrNotFound
	}
	return nil
}

// generatePublicToken returns 32 bytes of crypto randomness as url-safe base64,
// giving a ~43-character token with 256 bits of entropy.
func generatePublicToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
