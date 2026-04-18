package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"assignment3/internal/models"

	"github.com/gorilla/mux"
	"os"
	"io"
	"path/filepath"
)

type newsRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (h *APIHandler) GetNewsList(w http.ResponseWriter, r *http.Request) {
	items, err := h.newsService.GetAllNews()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, items)
}

func (h *APIHandler) GetNews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid news ID", http.StatusBadRequest)
		return
	}

	item, err := h.newsService.GetNewsByID(id)
	if err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}
	respondJSON(w, item)
}

func (h *APIHandler) CreateNews(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to create news", http.StatusForbidden)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		respondError(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	
	imageURL := ""
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		os.MkdirAll("./web/uploads", os.ModePerm)
		
		fileName := strconv.Itoa(claims.UserID) + "_" + strconv.FormatInt(int64(header.Size), 10) + "_" + header.Filename
		filePath := filepath.Join("./web/uploads", fileName)
		
		out, err := os.Create(filePath)
		if err != nil {
			respondError(w, "Error saving file", http.StatusInternalServerError)
			return
		}
		defer out.Close()
		
		_, err = io.Copy(out, file)
		if err != nil {
			respondError(w, "Error copying file", http.StatusInternalServerError)
			return
		}
		imageURL = "/uploads/" + fileName
	}

	item, err := h.newsService.CreateNews(claims.UserID, title, content, imageURL)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func (h *APIHandler) UpdateNews(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to update news", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid news ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		respondError(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	
	imageURL := r.FormValue("existing_image")
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		os.MkdirAll("./web/uploads", os.ModePerm)
		fileName := strconv.Itoa(id) + "_" + header.Filename
		filePath := filepath.Join("./web/uploads", fileName)
		out, err := os.Create(filePath)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			imageURL = "/uploads/" + fileName
		}
	}

	item, err := h.newsService.UpdateNews(id, title, content, imageURL)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, item)
}

func (h *APIHandler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to delete news", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid news ID", http.StatusBadRequest)
		return
	}

	if err := h.newsService.DeleteNews(id); err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

