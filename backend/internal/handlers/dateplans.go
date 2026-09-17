package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jake/datenight/backend/internal/models"
	"github.com/jake/datenight/backend/internal/store"
)

type DatePlans struct {
	store *store.DatePlanStore
}

func NewDatePlans(store *store.DatePlanStore) *DatePlans {
	return &DatePlans{store: store}
}

func (h *DatePlans) List(w http.ResponseWriter, r *http.Request) {
	plans, err := h.store.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list date plans")
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (h *DatePlans) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date plan id")
		return
	}

	plan, err := h.store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "date plan not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get date plan")
		return
	}

	writeJSON(w, http.StatusOK, plan)
}

func (h *DatePlans) Create(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeDatePlan(w, r)
	if !ok {
		return
	}

	plan, err := h.store.Create(r.Context(), input)
	if errors.Is(err, store.ErrInvalidRestaurant) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create date plan")
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/date-plans/%d", plan.ID))
	writeJSON(w, http.StatusCreated, plan)
}

func (h *DatePlans) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date plan id")
		return
	}

	input, ok := decodeDatePlan(w, r)
	if !ok {
		return
	}

	plan, err := h.store.Update(r.Context(), id, input)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "date plan not found")
		return
	}
	if errors.Is(err, store.ErrInvalidRestaurant) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update date plan")
		return
	}

	writeJSON(w, http.StatusOK, plan)
}

func (h *DatePlans) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date plan id")
		return
	}

	err = h.store.Delete(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "date plan not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete date plan")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *DatePlans) DeleteStop(w http.ResponseWriter, r *http.Request) {
	planID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date plan id")
		return
	}
	stopID, err := strconv.ParseInt(r.PathValue("stopId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid stop id")
		return
	}

	err = h.store.RemoveStop(r.Context(), planID, stopID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "stop not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove stop")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeDatePlan(w http.ResponseWriter, r *http.Request) (models.DatePlanInput, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input models.DatePlanInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return models.DatePlanInput{}, false
	}

	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return models.DatePlanInput{}, false
	}

	return input, true
}
