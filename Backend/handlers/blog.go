package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"blogapp/backend/db"
	"blogapp/backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BlogHandler struct {
	db *db.Mongo
}

func NewBlogHandler(database *db.Mongo) *BlogHandler {
	return &BlogHandler{db: database}
}

func (h *BlogHandler) GetBlogs(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	cursor, err := h.db.Blogs().Find(ctx, bson.M{})
	if err != nil {
		log.Printf("error fetching blogs: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": "Internal server error",
		})
		return
	}
	defer cursor.Close(ctx)

	blogList := make([]models.Blog, 0)
	if err := cursor.All(ctx, &blogList); err != nil {
		log.Printf("error decoding blogs: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": "Internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"blogList": blogList,
	})
}

func (h *BlogHandler) AddBlog(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid request body",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	blog := models.Blog{
		ID:          primitive.NewObjectID(),
		Title:       body.Title,
		Description: body.Description,
		Date:        time.Now(),
	}

	if _, err := h.db.Blogs().InsertOne(ctx, blog); err != nil {
		log.Printf("error adding blog: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Unable to add blog! please try again later",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Blog added successfully",
	})
}

func (h *BlogHandler) DeleteBlog(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := primitive.ObjectIDFromHex(rawID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"message": "Blog not found",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	res, err := h.db.Blogs().DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		log.Printf("error deleting blog: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Unable to delete blog ! please try again later",
		})
		return
	}
	if res.DeletedCount == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"message": "Blog not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Blog deleted successfully",
	})
}

func (h *BlogHandler) UpdateBlog(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := primitive.ObjectIDFromHex(rawID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"message": "Blog not found",
		})
		return
	}

	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"message": "Invalid request body",
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var updated models.Blog
	err = h.db.Blogs().FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"title":       body.Title,
			"description": body.Description,
		}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			writeJSON(w, http.StatusNotFound, map[string]any{
				"message": "Blog not found",
			})
			return
		}
		log.Printf("error updating blog: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"message": "Unable to update blog! Please try again later",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"updatedBlog": updated,
	})
}
