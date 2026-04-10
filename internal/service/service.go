// Package service contains the business logic of the wishlist application.
// Services depend only on repository interfaces, which keeps them trivially unit-testable.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/wishlist/api/internal/domain"
)

// UserRepository abstracts user persistence.
type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

// WishlistRepository abstracts wishlist persistence.
type WishlistRepository interface {
	Create(ctx context.Context, userID uuid.UUID, title, description string, eventDate *time.Time, publicToken string) (*domain.Wishlist, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Wishlist, error)
	GetByToken(ctx context.Context, token string) (*domain.Wishlist, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Wishlist, error)
	Update(ctx context.Context, id, userID uuid.UUID, title, description string, eventDate *time.Time) (*domain.Wishlist, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

// ItemRepository abstracts wishlist item persistence.
type ItemRepository interface {
	Create(ctx context.Context, wishlistID uuid.UUID, title, description, productURL string, priority int) (*domain.WishlistItem, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.WishlistItem, error)
	ListByWishlist(ctx context.Context, wishlistID uuid.UUID) ([]domain.WishlistItem, error)
	Update(ctx context.Context, id, wishlistID uuid.UUID, title, description, productURL string, priority int) (*domain.WishlistItem, error)
	Delete(ctx context.Context, id, wishlistID uuid.UUID) error
	Reserve(ctx context.Context, itemID, wishlistID uuid.UUID) (*domain.WishlistItem, error)
}

// TokenIssuer creates auth tokens for users.
type TokenIssuer interface {
	Issue(userID uuid.UUID) (string, time.Time, error)
}
