package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"walletapi/internal/core/domain"
	"walletapi/internal/core/ports"
	"walletapi/internal/core/services"
	"walletapi/middlewares"
	"walletapi/utils"
)

type TransactionHandler struct {
	service ports.TransactionService
}

func NewTransactionHandler(s ports.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: s}
}

// HandleTransactions -> GET list, POST create
func (h *TransactionHandler) HandleTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID, ok := middlewares.GetUserID(r)
	if !ok || userID == 0 {
		log.Printf("[WARN] Transactions: Missing or invalid token")
		utils.WriteJSONError(w, http.StatusUnauthorized, "missing or invalid token")
		return
	}

	switch r.Method {
	case http.MethodGet:
		log.Printf("[INFO] Transactions: GET - Fetching transactions for User ID %d", userID)
		list, err := h.service.ListByUser(r.Context(), userID)
		if err != nil {
			log.Printf("[ERROR] Transactions: GET failed for User ID %d - %v", userID, err)
			utils.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		log.Printf("[INFO] Transactions: GET successful - User ID %d has %d transactions", userID, len(list))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var req struct {
			Amount      float64 `json:"amount"`
			Type        string  `json:"type"`
			Category    string  `json:"category"`
			Description string  `json:"description"`
			Date        string  `json:"date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("[WARN] Transactions: POST - Invalid JSON - %v", err)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
			return
		}
		// parse date
		var d time.Time
		if req.Date != "" {
			d, _ = time.Parse(time.RFC3339, req.Date)
		} else {
			d = time.Now()
		}
		tx := &domain.Transaction{
			Amount:      req.Amount,
			Type:        req.Type,
			Category:    req.Category,
			Description: req.Description,
			Date:        d,
			CreatedAt:   time.Now(),
		}
		log.Printf("[INFO] Transactions: POST - Creating transaction for User ID %d - Amount: %.2f, Type: %s, Category: %s", userID, req.Amount, req.Type, req.Category)
		created, err := h.service.Create(r.Context(), userID, tx)
		if err != nil {
			status := http.StatusInternalServerError
			if err == services.ErrAmountZero {
				status = http.StatusBadRequest
			}
			log.Printf("[WARN] Transactions: POST failed for User ID %d - %v", userID, err)
			utils.WriteJSONError(w, status, err.Error())
			return
		}
		log.Printf("[INFO] Transactions: POST successful - Created transaction ID %d for User ID %d", created.ID, userID)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)
	default:
		log.Printf("[WARN] Transactions: Invalid method %s", r.Method)
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
	}
}

// HandleTransactionByID -> PUT, DELETE
func (h *TransactionHandler) HandleTransactionByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// path: /api/transactions/{id}
	idStr := r.URL.Path[len("/api/transactions/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		log.Printf("[WARN] TransactionByID: Invalid transaction ID - %s", idStr)
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid id"})
		return
	}
	userID, ok := middlewares.GetUserID(r)
	if !ok || userID == 0 {
		log.Printf("[WARN] TransactionByID: Missing or invalid token for transaction ID %d", id)
		utils.WriteJSONError(w, http.StatusUnauthorized, "missing or invalid token")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var req struct {
			Amount      float64 `json:"amount"`
			Type        string  `json:"type"`
			Category    string  `json:"category"`
			Description string  `json:"description"`
			Date        string  `json:"date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("[WARN] TransactionByID: PUT - Invalid JSON for transaction ID %d - %v", id, err)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
			return
		}
		var d time.Time
		if req.Date != "" {
			d, _ = time.Parse(time.RFC3339, req.Date)
		} else {
			d = time.Now()
		}
		tx := &domain.Transaction{
			ID:          id,
			Amount:      req.Amount,
			Type:        req.Type,
			Category:    req.Category,
			Description: req.Description,
			Date:        d,
		}
		log.Printf("[INFO] TransactionByID: PUT - Updating transaction ID %d for User ID %d - New Amount: %.2f", id, userID, req.Amount)
		updated, err := h.service.Update(r.Context(), userID, tx)
		if err != nil {
			status := http.StatusInternalServerError
			switch err {
			case services.ErrNotFound:
				status = http.StatusNotFound
				log.Printf("[WARN] TransactionByID: PUT - Transaction ID %d not found", id)
			case services.ErrForbidden:
				status = http.StatusForbidden
				log.Printf("[WARN] TransactionByID: PUT - User ID %d does not own transaction ID %d", userID, id)
			case services.ErrAmountZero:
				status = http.StatusBadRequest
				log.Printf("[WARN] TransactionByID: PUT - Invalid amount for transaction ID %d", id)
			default:
				log.Printf("[ERROR] TransactionByID: PUT - Error updating transaction ID %d - %v", id, err)
			}
			utils.WriteJSONError(w, status, err.Error())
			return
		}
		log.Printf("[INFO] TransactionByID: PUT successful - Updated transaction ID %d", id)
		json.NewEncoder(w).Encode(updated)
	case http.MethodDelete:
		log.Printf("[INFO] TransactionByID: DELETE - Deleting transaction ID %d for User ID %d", id, userID)
		if err := h.service.Delete(r.Context(), userID, id); err != nil {
			status := http.StatusInternalServerError
			switch err {
			case services.ErrNotFound:
				status = http.StatusNotFound
				log.Printf("[WARN] TransactionByID: DELETE - Transaction ID %d not found", id)
			case services.ErrForbidden:
				status = http.StatusForbidden
				log.Printf("[WARN] TransactionByID: DELETE - User ID %d does not own transaction ID %d", userID, id)
			default:
				log.Printf("[ERROR] TransactionByID: DELETE - Error deleting transaction ID %d - %v", id, err)
			}
			utils.WriteJSONError(w, status, err.Error())
			return
		}
		log.Printf("[INFO] TransactionByID: DELETE successful - Deleted transaction ID %d", id)
		w.WriteHeader(http.StatusNoContent)
	default:
		log.Printf("[WARN] TransactionByID: Invalid method %s for transaction ID %d", r.Method, id)
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
	}
}
