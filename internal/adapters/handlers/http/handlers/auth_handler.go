package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"walletapi/auth"
	"walletapi/internal/core/ports"
	"walletapi/internal/core/services"
	"walletapi/utils"
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
}

type AuthHandler struct {
	service ports.UserService
}

func NewAuthHandler(service ports.UserService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("[WARN] Register: Invalid method %s", r.Method)
		utils.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[WARN] Register: Invalid request payload - %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		log.Printf("[WARN] Register: Missing required fields for email %s", req.Email)
		utils.WriteJSONError(w, http.StatusBadRequest, "name, email and password are required")
		return
	}

	log.Printf("[INFO] Register: Attempting to register user %s with email %s", req.Name, req.Email)
	user, err := h.service.Register(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		if err == services.ErrEmailAlreadyRegistered {
			log.Printf("[WARN] Register: Email already registered - %s", req.Email)
			utils.WriteJSONError(w, http.StatusBadRequest, "email already registered")
			return
		}
		log.Printf("[ERROR] Register: Failed to create user %s - %v", req.Email, err)
		utils.WriteJSONError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	log.Printf("[INFO] Register: User successfully registered - ID: %d, Email: %s", user.ID, user.Email)
	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("[WARN] Login: Invalid method %s", r.Method)
		utils.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[WARN] Login: Invalid request payload - %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.Email == "" || req.Password == "" {
		log.Printf("[WARN] Login: Missing email or password")
		utils.WriteJSONError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	log.Printf("[INFO] Login: Attempting to authenticate user with email %s", req.Email)
	user, err := h.service.Authenticate(r.Context(), req.Email, req.Password)
	if err != nil {
		log.Printf("[WARN] Login: Authentication failed for email %s", req.Email)
		utils.WriteJSONError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		log.Printf("[ERROR] Login: Failed to generate token for user ID %d - %v", user.ID, err)
		utils.WriteJSONError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	log.Printf("[INFO] Login: User successfully authenticated - ID: %d, Email: %s", user.ID, user.Email)
	resp := loginResponse{
		Token: token,
	}
	resp.User.ID = user.ID
	resp.User.Name = user.Name
	resp.User.Email = user.Email

	utils.WriteJSON(w, http.StatusOK, resp)
}
