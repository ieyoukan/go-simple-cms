package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/ieyoukan/go-simple-cms/internal/repository"
)

type ArticleHandler struct {
	repo *repository.ArticleRepository
}

func NewArticleHandler(repo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

// ListArticles は記事一覧を JSON で返します (GET /api/articles)
func (h *ArticleHandler) ListArticles(w http.ResponseWriter, r *http.Request) {
	articles := h.repo.FindAll()
	writeJSON(w, http.StatusOK, articles)
}

// GetArticle は ID 指定の記事を1件 JSON で返します (GET /api/articles/{id})
func (h *ArticleHandler) GetArticle(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	article, ok := h.repo.FindByID(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	writeJSON(w, http.StatusOK, article)
}

// writeJSON は値を JSON としてレスポンスに書き出します。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
