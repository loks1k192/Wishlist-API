package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/wishlist/api/internal/domain"
)

// PublicService exposes read-only access by public token plus the booking endpoint.
// No authentication is required; the opaque token itself is the capability.
type PublicService struct {
	wishlists WishlistRepository
	items     ItemRepository
}

func NewPublicService(wishlists WishlistRepository, items ItemRepository) *PublicService {
	return &PublicService{wishlists: wishlists, items: items}
}

// PublicView is the aggregate returned for public GET-by-token requests.
// Items expose their booking status so visitors see what is still available.
type PublicView struct {
	Wishlist *domain.Wishlist
	Items    []domain.WishlistItem
}

// GetByToken returns a public view of the wishlist identified by token.
func (s *PublicService) GetByToken(ctx context.Context, token string) (*PublicView, error) {
	if token == "" {
		return nil, domain.ErrNotFound
	}
	wl, err := s.wishlists.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	items, err := s.items.ListByWishlist(ctx, wl.ID)
	if err != nil {
		return nil, err
	}
	return &PublicView{Wishlist: wl, Items: items}, nil
}

// Reserve books an item in the wishlist identified by token.
// The token and item ID must match the same wishlist — cross-token item IDs are rejected.
func (s *PublicService) Reserve(ctx context.Context, token string, itemID uuid.UUID) (*domain.WishlistItem, error) {
	if token == "" {
		return nil, domain.ErrNotFound
	}
	wl, err := s.wishlists.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return s.items.Reserve(ctx, itemID, wl.ID)
}
