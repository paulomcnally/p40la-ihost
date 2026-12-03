package residential

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type handlers struct {
	service *Service
}

// register monta los endpoints del módulo (ARCH-MODULES).
func (h *handlers) register(mux *http.ServeMux, auth func(http.Handler) http.Handler) {
	mux.Handle("GET /api/residentials", auth(http.HandlerFunc(h.list)))
	mux.Handle("POST /api/residentials", auth(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/residentials/{id}", auth(http.HandlerFunc(h.get)))
	mux.Handle("PUT /api/residentials/{id}", auth(http.HandlerFunc(h.update)))
	mux.Handle("DELETE /api/residentials/{id}", auth(http.HandlerFunc(h.delete)))
	mux.Handle("GET /api/residentials/{id}/services", auth(http.HandlerFunc(h.services)))

	mux.Handle("GET /api/residential-expenses", auth(http.HandlerFunc(h.listExpenses)))
	mux.Handle("POST /api/residential-expenses", auth(http.HandlerFunc(h.createExpense)))
	mux.Handle("GET /api/residential-expenses/{id}", auth(http.HandlerFunc(h.getExpense)))
	mux.Handle("PUT /api/residential-expenses/{id}", auth(http.HandlerFunc(h.updateExpense)))
	mux.Handle("DELETE /api/residential-expenses/{id}", auth(http.HandlerFunc(h.deleteExpense)))
}

func (h *handlers) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	activeOnly := query.Get("active") != "0"
	items, err := h.service.List(r.Context(), activeOnly, query.Get("q"))
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *handlers) create(w http.ResponseWriter, r *http.Request) {
	var input ResidentialInput
	if err := decodeJSON(r, &input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Create(r.Context(), input)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *handlers) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	item, err := h.service.Get(r.Context(), id)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var input ResidentialInput
	if err := decodeJSON(r, &input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Residencial eliminado"})
}

func (h *handlers) services(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	items, err := h.service.ListServices(r.Context(), id)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *handlers) listExpenses(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := ExpenseFilter{Kind: strings.TrimSpace(query.Get("kind"))}
	if value := query.Get("residential_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			respondError(w, http.StatusBadRequest, "invalid_id", "residential_id inválido")
			return
		}
		filter.ResidentialID = &id
	}
	if value := query.Get("home_id"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			respondError(w, http.StatusBadRequest, "invalid_id", "home_id inválido")
			return
		}
		filter.HomeID = &id
	}
	if value := query.Get("year"); value != "" {
		year, err := strconv.Atoi(value)
		if err != nil || year < 1900 || year > 3000 {
			respondError(w, http.StatusBadRequest, "invalid_year", "year inválido")
			return
		}
		filter.Year = year
	}
	if value := query.Get("paid"); value == "1" || value == "true" {
		paid := true
		filter.Paid = &paid
	} else if value == "0" || value == "false" {
		paid := false
		filter.Paid = &paid
	}
	list, err := h.service.ListExpenses(r.Context(), filter)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, list)
}

func (h *handlers) createExpense(w http.ResponseWriter, r *http.Request) {
	var input ExpenseInput
	if err := decodeJSON(r, &input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.CreateExpense(r.Context(), input)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *handlers) getExpense(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	item, err := h.service.GetExpense(r.Context(), id)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) updateExpense(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var input ExpenseInput
	if err := decodeJSON(r, &input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.UpdateExpense(r.Context(), id, input)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	if err := h.service.DeleteExpense(r.Context(), id); err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Gasto común eliminado"})
}

func respondModuleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrResidentialNotFound):
		respondError(w, http.StatusNotFound, "residential_not_found", err.Error())
	case errors.Is(err, ErrExpenseNotFound):
		respondError(w, http.StatusNotFound, "residential_expense_not_found", err.Error())
	case errors.Is(err, ErrHomeNotFound):
		respondError(w, http.StatusNotFound, "home_not_found", err.Error())
	case errors.Is(err, ErrCurrencyNotFound):
		respondError(w, http.StatusNotFound, "currency_not_found", err.Error())
	case errors.Is(err, ErrResidentialExists):
		respondError(w, http.StatusConflict, "residential_exists", err.Error())
	case errors.Is(err, ErrResidentialInUse):
		respondError(w, http.StatusConflict, "residential_in_use", err.Error())
	case errors.Is(err, ErrHomeNotInResidential):
		respondError(w, http.StatusUnprocessableEntity, "home_not_in_residential", err.Error())
	case errors.Is(err, ErrInvalidResidential):
		respondError(w, http.StatusUnprocessableEntity, "residential_invalid", err.Error())
	case errors.Is(err, ErrInvalidExpense):
		respondError(w, http.StatusUnprocessableEntity, "residential_expense_invalid", err.Error())
	default:
		respondError(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}

func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, map[string]string{"error": code, "message": message})
}
