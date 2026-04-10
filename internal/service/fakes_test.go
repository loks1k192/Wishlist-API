package service

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/wishlist/api/internal/domain"
)

// fakeUserRepo is an in-memory UserRepository used in unit tests.
type fakeUserRepo struct {
	mu      sync.Mutex
	byEmail map[string]*domain.User
	byID    map[uuid.UUID]*domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byEmail: make(map[string]*domain.User),
		byID:    make(map[uuid.UUID]*domain.User),
	}
}

func (r *fakeUserRepo) Create(_ context.Context, email, hash string) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byEmail[email]; ok {
		return nil, domain.ErrEmailAlreadyTaken
	}
	u := &domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	r.byEmail[email] = u
	r.byID[u.ID] = u
	return u, nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.byEmail[email]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeUserRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u, ok := r.byID[id]; ok {
		return u, nil
	}
	return nil, domain.ErrNotFound
}

// fakeWishlistRepo is an in-memory WishlistRepository.
type fakeWishlistRepo struct {
	mu        sync.Mutex
	byID      map[uuid.UUID]*domain.Wishlist
	byToken   map[string]*domain.Wishlist
	tokenTake map[string]bool // forced collisions for token-retry testing
}

func newFakeWishlistRepo() *fakeWishlistRepo {
	return &fakeWishlistRepo{
		byID:      make(map[uuid.UUID]*domain.Wishlist),
		byToken:   make(map[string]*domain.Wishlist),
		tokenTake: make(map[string]bool),
	}
}

func (r *fakeWishlistRepo) Create(_ context.Context, userID uuid.UUID, title, description string, eventDate *time.Time, token string) (*domain.Wishlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byToken[token]; ok {
		return nil, domain.ErrDuplicate
	}
	now := time.Now().UTC()
	w := &domain.Wishlist{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Description: description,
		EventDate:   eventDate,
		PublicToken: token,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.byID[w.ID] = w
	r.byToken[token] = w
	return w, nil
}

func (r *fakeWishlistRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Wishlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if w, ok := r.byID[id]; ok {
		return w, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeWishlistRepo) GetByToken(_ context.Context, token string) (*domain.Wishlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if w, ok := r.byToken[token]; ok {
		return w, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeWishlistRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Wishlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Wishlist
	for _, w := range r.byID {
		if w.UserID == userID {
			out = append(out, *w)
		}
	}
	return out, nil
}

func (r *fakeWishlistRepo) Update(_ context.Context, id, userID uuid.UUID, title, description string, eventDate *time.Time) (*domain.Wishlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, ok := r.byID[id]
	if !ok || w.UserID != userID {
		return nil, domain.ErrNotFound
	}
	w.Title = title
	w.Description = description
	w.EventDate = eventDate
	w.UpdatedAt = time.Now().UTC()
	return w, nil
}

func (r *fakeWishlistRepo) Delete(_ context.Context, id, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, ok := r.byID[id]
	if !ok || w.UserID != userID {
		return domain.ErrNotFound
	}
	delete(r.byID, id)
	delete(r.byToken, w.PublicToken)
	return nil
}

// fakeItemRepo is an in-memory ItemRepository.
type fakeItemRepo struct {
	mu   sync.Mutex
	byID map[uuid.UUID]*domain.WishlistItem
}

func newFakeItemRepo() *fakeItemRepo {
	return &fakeItemRepo{byID: make(map[uuid.UUID]*domain.WishlistItem)}
}

func (r *fakeItemRepo) Create(_ context.Context, wishlistID uuid.UUID, title, description, url string, priority int) (*domain.WishlistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	it := &domain.WishlistItem{
		ID:          uuid.New(),
		WishlistID:  wishlistID,
		Title:       title,
		Description: description,
		ProductURL:  url,
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.byID[it.ID] = it
	return it, nil
}

func (r *fakeItemRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.WishlistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.byID[id]; ok {
		return it, nil
	}
	return nil, domain.ErrNotFound
}

func (r *fakeItemRepo) ListByWishlist(_ context.Context, wishlistID uuid.UUID) ([]domain.WishlistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.WishlistItem
	for _, it := range r.byID {
		if it.WishlistID == wishlistID {
			out = append(out, *it)
		}
	}
	return out, nil
}

func (r *fakeItemRepo) Update(_ context.Context, id, wishlistID uuid.UUID, title, description, url string, priority int) (*domain.WishlistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.byID[id]
	if !ok || it.WishlistID != wishlistID {
		return nil, domain.ErrNotFound
	}
	it.Title = title
	it.Description = description
	it.ProductURL = url
	it.Priority = priority
	it.UpdatedAt = time.Now().UTC()
	return it, nil
}

func (r *fakeItemRepo) Delete(_ context.Context, id, wishlistID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.byID[id]
	if !ok || it.WishlistID != wishlistID {
		return domain.ErrNotFound
	}
	delete(r.byID, id)
	return nil
}

func (r *fakeItemRepo) Reserve(_ context.Context, itemID, wishlistID uuid.UUID) (*domain.WishlistItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.byID[itemID]
	if !ok || it.WishlistID != wishlistID {
		return nil, domain.ErrNotFound
	}
	if it.IsReserved {
		return nil, domain.ErrAlreadyReserved
	}
	now := time.Now().UTC()
	it.IsReserved = true
	it.ReservedAt = &now
	it.UpdatedAt = now
	return it, nil
}

// fakeTokenIssuer returns predictable tokens for tests.
type fakeTokenIssuer struct{}

func (fakeTokenIssuer) Issue(id uuid.UUID) (string, time.Time, error) {
	return "token-" + id.String(), time.Now().Add(time.Hour), nil
}
