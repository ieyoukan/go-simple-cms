package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ieyoukan/go-simple-cms/internal/handler"
)

func NewRouter(h *handler.ArticleHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/articles", h.ListArticles)
	r.Get("/api/articles/{id}", h.GetArticle)
	return r
}
