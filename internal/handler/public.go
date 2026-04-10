package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/wishlist/api/internal/httpx"
	"github.com/wishlist/api/internal/service"
)

// PublicHandler exposes token-based read + booking endpoints.
type PublicHandler struct {
	svc *service.PublicService
}

func NewPublicHandler(svc *service.PublicService) *PublicHandler {
	return &PublicHandler{svc: svc}
}

// GetByToken handles GET /api/v1/public/wishlists/{token}.
func (h *PublicHandler) GetByToken(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	view, err := h.svc.GetByToken(r.Context(), token)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	var date *string
	if view.Wishlist.EventDate != nil {
		d := view.Wishlist.EventDate.Format("2006-01-02")
		date = &d
	}
	httpx.WriteJSON(w, http.StatusOK, publicWishlistDTO{
		Title:       view.Wishlist.Title,
		Description: view.Wishlist.Description,
		EventDate:   date,
		Items:       toPublicItemDTOs(view.Items),
	})
}

// Reserve handles POST /api/v1/public/wishlists/{token}/items/{itemID}/reserve.
func (h *PublicHandler) Reserve(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	itemID, ok := parseUUIDParam(w, r, "itemID")
	if !ok {
		return
	}
	it, err := h.svc.Reserve(r.Context(), token, itemID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toPublicItemDTO(it))
}
