package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"blogapp/backend/db"
	"blogapp/backend/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	db        *db.Mongo
	jwtSecret []byte
}

func NewAuthHandler(database *db.Mongo, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		db:        database,
		jwtSecret: []byte(jwtSecret),
	}
}

func (h *AuthHandler) signToken(userID primitive.ObjectID) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"id":  userID.Hex(),
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.jwtSecret)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid request body",
		})
		return
	}

	name := strings.TrimSpace(body.Name)
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if name == "" || email == "" || len(body.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Name, email, and password (min 6 characters) are required",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var existing models.User
	err := h.db.Users().FindOne(ctx, bson.M{"email": email}).Decode(&existing)
	if err == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "User already exists",
		})
		return
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("register find error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	now := time.Now()
	newUser := models.User{
		ID:        primitive.NewObjectID(),
		Name:      name,
		Email:     email,
		Password:  string(hashed),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if _, err := h.db.Users().InsertOne(ctx, newUser); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"message": "User already exists",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	token, err := h.signToken(newUser.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "User registered successfully",
		"token":   token,
		"user": models.UserSummary{
			ID:    newUser.ID.Hex(),
			Name:  newUser.Name,
			Email: newUser.Email,
		},
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid email or password",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" || body.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid email or password",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var user models.User
	err := h.db.Users().FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"message": "Invalid email or password",
			})
			return
		}
		log.Printf("login find error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid email or password",
		})
		return
	}

	token, err := h.signToken(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Server error",
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login successful",
		"token":   token,
		"user": models.UserSummary{
			ID:    user.ID.Hex(),
			Name:  user.Name,
			Email: user.Email,
		},
	})
}
