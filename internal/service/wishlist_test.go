package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/wishlist/api/internal/domain"
)

func setupWishlistSvc() (*WishlistService, *fakeWishlistRepo, *fakeItemRepo) {
	wl := newFakeWishlistRepo()
	it := newFakeItemRepo()
	return NewWishlistService(wl, it), wl, it
}

func TestWishlistService_Create_GeneratesUniqueToken(t *testing.T) {
	svc, wl, _ := setupWishlistSvc()
	userID := uuid.New()
	date := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)

	w1, err := svc.Create(context.Background(), userID, CreateWishlistInput{Title: "A", Description: "d", EventDate: &date})
	require.NoError(t, err)
	require.NotEmpty(t, w1.PublicToken)

	w2, err := svc.Create(context.Background(), userID, CreateWishlistInput{Title: "B"})
	require.NoError(t, err)
	require.NotEqual(t, w1.PublicToken, w2.PublicToken)
	require.Equal(t, userID, w1.UserID)
	require.Len(t, wl.byToken, 2)
}

func TestWishlistService_Get_NonOwner_ReturnsNotFound(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "Mine"})
	require.NoError(t, err)

	_, err = svc.Get(context.Background(), outsiderID, w.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestWishlistService_Get_OwnerSees_NoReservationStatus(t *testing.T) {
	svc, _, items := setupWishlistSvc()
	ownerID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "Mine"})
	require.NoError(t, err)

	it, err := svc.CreateItem(context.Background(), ownerID, w.ID, CreateItemInput{Title: "Book", Priority: 3})
	require.NoError(t, err)

	// Simulate that someone booked the item via the public path.
	_, err = items.Reserve(context.Background(), it.ID, w.ID)
	require.NoError(t, err)

	agg, err := svc.Get(context.Background(), ownerID, w.ID)
	require.NoError(t, err)
	require.Len(t, agg.Items, 1)
	require.False(t, agg.Items[0].IsReserved, "owner must not see booking status")
	require.Nil(t, agg.Items[0].ReservedAt, "owner must not see booking time")
}

func TestWishlistService_CreateItem_ForeignWishlist_NotFound(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "Mine"})
	require.NoError(t, err)

	_, err = svc.CreateItem(context.Background(), outsiderID, w.ID, CreateItemInput{Title: "Hack", Priority: 1})
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestWishlistService_UpdateItem_ForeignWishlist_NotFound(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "Mine"})
	require.NoError(t, err)
	it, err := svc.CreateItem(context.Background(), ownerID, w.ID, CreateItemInput{Title: "Book", Priority: 3})
	require.NoError(t, err)

	_, err = svc.UpdateItem(context.Background(), outsiderID, w.ID, it.ID, UpdateItemInput{Title: "Pwned", Priority: 5})
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestWishlistService_DeleteItem_ForeignWishlist_NotFound(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "Mine"})
	require.NoError(t, err)
	it, err := svc.CreateItem(context.Background(), ownerID, w.ID, CreateItemInput{Title: "Book", Priority: 3})
	require.NoError(t, err)

	err = svc.DeleteItem(context.Background(), outsiderID, w.ID, it.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestWishlistService_Update_OnlyOwner(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "A"})
	require.NoError(t, err)

	_, err = svc.Update(context.Background(), outsiderID, w.ID, UpdateWishlistInput{Title: "B"})
	require.ErrorIs(t, err, domain.ErrNotFound)

	updated, err := svc.Update(context.Background(), ownerID, w.ID, UpdateWishlistInput{Title: "B"})
	require.NoError(t, err)
	require.Equal(t, "B", updated.Title)
}

func TestWishlistService_Delete_OnlyOwner(t *testing.T) {
	svc, _, _ := setupWishlistSvc()
	ownerID := uuid.New()
	outsiderID := uuid.New()

	w, err := svc.Create(context.Background(), ownerID, CreateWishlistInput{Title: "A"})
	require.NoError(t, err)

	err = svc.Delete(context.Background(), outsiderID, w.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	err = svc.Delete(context.Background(), ownerID, w.ID)
	require.NoError(t, err)
}
