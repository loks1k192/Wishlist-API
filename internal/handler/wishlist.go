package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/wishlist/api/internal/httpx"
	"github.com/wishlist/api/internal/service"
)

// WishlistHandler wraps the wishlist service for owner-scoped HTTP.
type WishlistHandler struct {
	svc           *service.WishlistService
	publicBaseURL string
}

func NewWishlistHandler(svc *service.WishlistService, publicBaseURL string) *WishlistHandler {
	return &WishlistHandler{svc: svc, publicBaseURL: publicBaseURL}
}

// --- Wishlists ---

// Create handles POST /api/v1/wishlists.
func (h *WishlistHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req wishlistCreateRequest
	if err := httpx.DecodeAndValidate(r, &req); err != nil {
		if errors.Is(err, httpx.ErrBadJSON) {
			httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: err.Error()})
			return
		}
		httpx.WriteError(w, err)
		return
	}
	date, err := parseEventDate(req.EventDate)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: "invalid event_date, expected YYYY-MM-DD"})
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	wl, err := h.svc.Create(r.Context(), userID, service.CreateWishlistInput{
		Title: req.Title, Description: req.Description, EventDate: date,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toWishlistDTO(wl, h.publicBaseURL))
}

// List handles GET /api/v1/wishlists.
func (h *WishlistHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := httpx.UserIDFromContext(r.Context())
	items, err := h.svc.List(r.Context(), userID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	out := make([]wishlistDTO, 0, len(items))
	for i := range items {
		out = append(out, toWishlistDTO(&items[i], h.publicBaseURL))
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// Get handles GET /api/v1/wishlists/{id}.
func (h *WishlistHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	agg, err := h.svc.Get(r.Context(), userID, id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	resp := wishlistWithItemsDTO{
		wishlistDTO: toWishlistDTO(agg.Wishlist, h.publicBaseURL),
		Items:       toOwnerItemDTOs(agg.Items),
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// Update handles PUT /api/v1/wishlists/{id}.
func (h *WishlistHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req wishlistUpdateRequest
	if err := httpx.DecodeAndValidate(r, &req); err != nil {
		if errors.Is(err, httpx.ErrBadJSON) {
			httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: err.Error()})
			return
		}
		httpx.WriteError(w, err)
		return
	}
	date, err := parseEventDate(req.EventDate)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: "invalid event_date, expected YYYY-MM-DD"})
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	wl, err := h.svc.Update(r.Context(), userID, id, service.UpdateWishlistInput{
		Title: req.Title, Description: req.Description, EventDate: date,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toWishlistDTO(wl, h.publicBaseURL))
}

// Delete handles DELETE /api/v1/wishlists/{id}.
func (h *WishlistHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Items ---

// CreateItem handles POST /api/v1/wishlists/{id}/items.
func (h *WishlistHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	wishlistID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req itemCreateRequest
	if err := httpx.DecodeAndValidate(r, &req); err != nil {
		if errors.Is(err, httpx.ErrBadJSON) {
			httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: err.Error()})
			return
		}
		httpx.WriteError(w, err)
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	it, err := h.svc.CreateItem(r.Context(), userID, wishlistID, service.CreateItemInput{
		Title: req.Title, Description: req.Description, ProductURL: req.ProductURL, Priority: req.Priority,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toOwnerItemDTO(it))
}

// UpdateItem handles PUT /api/v1/wishlists/{id}/items/{itemID}.
func (h *WishlistHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	wishlistID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	itemID, ok := parseUUIDParam(w, r, "itemID")
	if !ok {
		return
	}
	var req itemUpdateRequest
	if err := httpx.DecodeAndValidate(r, &req); err != nil {
		if errors.Is(err, httpx.ErrBadJSON) {
			httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: err.Error()})
			return
		}
		httpx.WriteError(w, err)
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	it, err := h.svc.UpdateItem(r.Context(), userID, wishlistID, itemID, service.UpdateItemInput{
		Title: req.Title, Description: req.Description, ProductURL: req.ProductURL, Priority: req.Priority,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toOwnerItemDTO(it))
}

// DeleteItem handles DELETE /api/v1/wishlists/{id}/items/{itemID}.
func (h *WishlistHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	wishlistID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	itemID, ok := parseUUIDParam(w, r, "itemID")
	if !ok {
		return
	}
	userID := httpx.UserIDFromContext(r.Context())
	if err := h.svc.DeleteItem(r.Context(), userID, wishlistID, itemID); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseUUIDParam extracts a UUID from the URL or writes a 400 response.
func parseUUIDParam(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	raw := chi.URLParam(r, name)
	id, err := uuid.Parse(raw)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorResponse{Error: "invalid " + name})
		return uuid.Nil, false
	}
	return id, true
}
