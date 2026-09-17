package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jake/datenight/backend/internal/models"
	"github.com/jake/datenight/backend/internal/store"
)

type Restaurants struct {
	store *store.RestaurantStore
}

func NewRestaurants(store *store.RestaurantStore) *Restaurants {
	return &Restaurants{store: store}
}

func (h *Restaurants) List(w http.ResponseWriter, r *http.Request) {
	filters, ok := parseRestaurantFilters(w, r)
	if !ok {
		return
	}

	var (
		restaurants []models.Restaurant
		err         error
	)
	if filters.HasAny() {
		restaurants, err = h.store.Search(r.Context(), filters)
	} else {
		restaurants, err = h.store.List(r.Context())
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list restaurants")
		return
	}

	writeJSON(w, http.StatusOK, restaurants)
}

func parseRestaurantFilters(w http.ResponseWriter, r *http.Request) (store.RestaurantFilters, bool) {
	query := r.URL.Query()

	filters := store.RestaurantFilters{
		Query:   strings.TrimSpace(query.Get("q")),
		Cuisine: strings.TrimSpace(query.Get("cuisine")),
	}

	if raw := query.Get("lat"); raw != "" {
		lat, err := strconv.ParseFloat(raw, 64)
		if err != nil || lat < -90 || lat > 90 {
			writeError(w, http.StatusBadRequest, "invalid lat")
			return store.RestaurantFilters{}, false
		}
		filters.Latitude = &lat
	}

	if raw := query.Get("lon"); raw != "" {
		lon, err := strconv.ParseFloat(raw, 64)
		if err != nil || lon < -180 || lon > 180 {
			writeError(w, http.StatusBadRequest, "invalid lon")
			return store.RestaurantFilters{}, false
		}
		filters.Longitude = &lon
	}

	if raw := query.Get("within_miles"); raw != "" {
		miles, err := strconv.ParseFloat(raw, 64)
		if err != nil || miles <= 0 {
			writeError(w, http.StatusBadRequest, "invalid within_miles")
			return store.RestaurantFilters{}, false
		}
		filters.WithinMiles = miles
	}

	hasLocation := filters.Latitude != nil || filters.Longitude != nil || filters.WithinMiles != 0
	completeLocation := filters.Latitude != nil && filters.Longitude != nil && filters.WithinMiles != 0
	if hasLocation && !completeLocation {
		writeError(w, http.StatusBadRequest, "lat, lon, and within_miles must be provided together")
		return store.RestaurantFilters{}, false
	}

	return filters, true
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

func decodeRestaurant(w http.ResponseWriter, r *http.Request) (models.RestaurantInput, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input models.RestaurantInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return models.RestaurantInput{}, false
	}

	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return models.RestaurantInput{}, false
	}

	return input, true
}

func (h *Restaurants) Create(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeRestaurant(w, r)
	if !ok {
		return
	}

	restaurant, err := h.store.Create(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create restaurant")
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/restaurants/%d", restaurant.ID))
	writeJSON(w, http.StatusCreated, restaurant)
}

func (h *Restaurants) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}

	input, ok := decodeRestaurant(w, r)
	if !ok {
		return
	}

	restaurant, err := h.store.Update(r.Context(), id, input)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "restaurant not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update restaurant")
		return
	}

	writeJSON(w, http.StatusOK, restaurant)
}

func (h *Restaurants) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}

	err = h.store.Delete(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "restaurant not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete restaurant")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
