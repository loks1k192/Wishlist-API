package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/wishlist/api/internal/domain"
)

func TestPublicService_GetByToken_ReturnsItems(t *testing.T) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	owner := NewWishlistService(wl, it)
	pub := NewPublicService(wl, it)

	userID := uuid.New()
	w, err := owner.Create(context.Background(), userID, CreateWishlistInput{Title: "Party"})
	require.NoError(t, err)
	_, err = owner.CreateItem(context.Background(), userID, w.ID, CreateItemInput{Title: "Cake", Priority: 5})
	require.NoError(t, err)

	view, err := pub.GetByToken(context.Background(), w.PublicToken)
	require.NoError(t, err)
	require.Equal(t, "Party", view.Wishlist.Title)
	require.Len(t, view.Items, 1)
}

func TestPublicService_GetByToken_UnknownToken(t *testing.T) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	pub := NewPublicService(wl, it)

	_, err := pub.GetByToken(context.Background(), "nope")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestPublicService_Reserve_Success(t *testing.T) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	owner := NewWishlistService(wl, it)
	pub := NewPublicService(wl, it)

	userID := uuid.New()
	w, err := owner.Create(context.Background(), userID, CreateWishlistInput{Title: "Party"})
	require.NoError(t, err)
	item, err := owner.CreateItem(context.Background(), userID, w.ID, CreateItemInput{Title: "Cake", Priority: 5})
	require.NoError(t, err)

	reserved, err := pub.Reserve(context.Background(), w.PublicToken, item.ID)
	require.NoError(t, err)
	require.True(t, reserved.IsReserved)
	require.NotNil(t, reserved.ReservedAt)
}

func TestPublicService_Reserve_Twice_ReturnsConflict(t *testing.T) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	owner := NewWishlistService(wl, it)
	pub := NewPublicService(wl, it)

	userID := uuid.New()
	w, err := owner.Create(context.Background(), userID, CreateWishlistInput{Title: "Party"})
	require.NoError(t, err)
	item, err := owner.CreateItem(context.Background(), userID, w.ID, CreateItemInput{Title: "Cake", Priority: 5})
	require.NoError(t, err)

	_, err = pub.Reserve(context.Background(), w.PublicToken, item.ID)
	require.NoError(t, err)

	_, err = pub.Reserve(context.Background(), w.PublicToken, item.ID)
	require.ErrorIs(t, err, domain.ErrAlreadyReserved)
}

func TestPublicService_Reserve_CrossWishlistItem_NotFound(t *testing.T) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	owner := NewWishlistService(wl, it)
	pub := NewPublicService(wl, it)

	aliceID := uuid.New()
	bobID := uuid.New()

	wA, err := owner.Create(context.Background(), aliceID, CreateWishlistInput{Title: "A"})
	require.NoError(t, err)
	wB, err := owner.Create(context.Background(), bobID, CreateWishlistInput{Title: "B"})
	require.NoError(t, err)
	_ = wB

	aliceItem, err := owner.CreateItem(context.Background(), aliceID, wA.ID, CreateItemInput{Title: "Cake", Priority: 5})
	require.NoError(t, err)

	// Use Bob's token but Alice's item id — must fail.
	_, err = pub.Reserve(context.Background(), wB.PublicToken, aliceItem.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestPublicService_Reserve_Concurrent_OnlyOneWins(t *testing.T) {
	// Proves the fake repo preserves "reserved only once" semantics under sequential calls.
	// The real repo uses SELECT ... FOR UPDATE to enforce this under true concurrency.
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	owner := NewWishlistService(wl, it)
	pub := NewPublicService(wl, it)

	userID := uuid.New()
	w, err := owner.Create(context.Background(), userID, CreateWishlistInput{Title: "Party"})
	require.NoError(t, err)
	item, err := owner.CreateItem(context.Background(), userID, w.ID, CreateItemInput{Title: "Cake", Priority: 5})
	require.NoError(t, err)

	const n = 20
	var wg sync.WaitGroup
	var wins int32
	var conflicts int32
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := pub.Reserve(context.Background(), w.PublicToken, item.ID)
			if err == nil {
				atomic.AddInt32(&wins, 1)
			} else if err == domain.ErrAlreadyReserved {
				atomic.AddInt32(&conflicts, 1)
			} else {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, int32(1), wins)
	require.Equal(t, int32(n-1), conflicts)
}
