package domain

import (
	"time"

	"github.com/google/uuid"
)

// User is a registered account.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// Wishlist is owned by a single user and shared publicly via PublicToken.
type Wishlist struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	EventDate   *time.Time `json:"event_date,omitempty"`
	PublicToken string     `json:"public_token"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// WishlistItem is a single gift entry inside a wishlist.
type WishlistItem struct {
	ID          uuid.UUID  `json:"id"`
	WishlistID  uuid.UUID  `json:"wishlist_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ProductURL  string     `json:"product_url"`
	Priority    int        `json:"priority"`
	IsReserved  bool       `json:"is_reserved"`
	ReservedAt  *time.Time `json:"reserved_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
