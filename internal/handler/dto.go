package handler

import (
	"time"

	"github.com/google/uuid"

	"github.com/wishlist/api/internal/domain"
)

// ---- Auth ----

type registerRequest struct {
	Email    string `json:"email"    validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email"    validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=1,max=72"`
}

type authResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      userDTO   `json:"user"`
}

type userDTO struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func toUserDTO(u *domain.User) userDTO {
	return userDTO{ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt}
}

// ---- Wishlist ----

type wishlistCreateRequest struct {
	Title       string  `json:"title"       validate:"required,min=1,max=200"`
	Description string  `json:"description" validate:"max=2000"`
	// RFC3339 full-date (YYYY-MM-DD). Empty or omitted means "no date".
	EventDate string `json:"event_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

type wishlistUpdateRequest struct {
	Title       string `json:"title"       validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=2000"`
	EventDate   string `json:"event_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

type wishlistDTO struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	EventDate   *string   `json:"event_date,omitempty"`
	PublicToken string    `json:"public_token"`
	PublicURL   string    `json:"public_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type wishlistWithItemsDTO struct {
	wishlistDTO
	Items []itemOwnerDTO `json:"items"`
}

func toWishlistDTO(w *domain.Wishlist, publicBaseURL string) wishlistDTO {
	var date *string
	if w.EventDate != nil {
		d := w.EventDate.Format("2006-01-02")
		date = &d
	}
	return wishlistDTO{
		ID:          w.ID,
		Title:       w.Title,
		Description: w.Description,
		EventDate:   date,
		PublicToken: w.PublicToken,
		PublicURL:   publicBaseURL + "/p/" + w.PublicToken,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}
}

// ---- Items ----

type itemCreateRequest struct {
	Title       string `json:"title"       validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=2000"`
	ProductURL  string `json:"product_url" validate:"omitempty,url,max=2000"`
	Priority    int    `json:"priority"    validate:"required,gte=1,lte=5"`
}

type itemUpdateRequest struct {
	Title       string `json:"title"       validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=2000"`
	ProductURL  string `json:"product_url" validate:"omitempty,url,max=2000"`
	Priority    int    `json:"priority"    validate:"required,gte=1,lte=5"`
}

// itemOwnerDTO hides booking state from the owner (preserves surprise).
type itemOwnerDTO struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ProductURL  string    `json:"product_url"`
	Priority    int       `json:"priority"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// itemPublicDTO is what visitors see by token (includes booking state).
type itemPublicDTO struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ProductURL  string     `json:"product_url"`
	Priority    int        `json:"priority"`
	IsReserved  bool       `json:"is_reserved"`
	ReservedAt  *time.Time `json:"reserved_at,omitempty"`
}

func toOwnerItemDTO(it *domain.WishlistItem) itemOwnerDTO {
	return itemOwnerDTO{
		ID:          it.ID,
		Title:       it.Title,
		Description: it.Description,
		ProductURL:  it.ProductURL,
		Priority:    it.Priority,
		CreatedAt:   it.CreatedAt,
		UpdatedAt:   it.UpdatedAt,
	}
}

func toOwnerItemDTOs(items []domain.WishlistItem) []itemOwnerDTO {
	out := make([]itemOwnerDTO, 0, len(items))
	for i := range items {
		out = append(out, toOwnerItemDTO(&items[i]))
	}
	return out
}

func toPublicItemDTO(it *domain.WishlistItem) itemPublicDTO {
	return itemPublicDTO{
		ID:          it.ID,
		Title:       it.Title,
		Description: it.Description,
		ProductURL:  it.ProductURL,
		Priority:    it.Priority,
		IsReserved:  it.IsReserved,
		ReservedAt:  it.ReservedAt,
	}
}

func toPublicItemDTOs(items []domain.WishlistItem) []itemPublicDTO {
	out := make([]itemPublicDTO, 0, len(items))
	for i := range items {
		out = append(out, toPublicItemDTO(&items[i]))
	}
	return out
}

// ---- Public ----

type publicWishlistDTO struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	EventDate   *string         `json:"event_date,omitempty"`
	Items       []itemPublicDTO `json:"items"`
}

// parseEventDate parses an "YYYY-MM-DD" string into *time.Time. "" means nil.
func parseEventDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
