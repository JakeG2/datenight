package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jake/datenight/backend/internal/store"
)

type Restaurants struct {
	store *store.RestaurantStore
}

func NewRestaurants(store *store.RestaurantStore) *Restaurants {
	return &Restaurants{store: store}
}

func (h *Restaurants) List(w http.ResponseWriter, r *http.Request) {
	restaurants, err := h.store.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list restaurants")
		return
	}

	writeJSON(w, http.StatusOK, restaurants)
}

func (h *Restaurants) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}

	restaurant, err := h.store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "restaurant not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get restaurant")
		return
	}

	writeJSON(w, http.StatusOK, restaurant)
}
