package main

import (
	"log"
	"net/http"

	"github.com/ieyoukan/go-simple-cms/internal/handler"
	"github.com/ieyoukan/go-simple-cms/internal/repository"
	"github.com/ieyoukan/go-simple-cms/internal/router"
)

func main() {
	// リポジトリとハンドラを用意
	repo := repository.NewArticleRepository()

	h := handler.NewArticleHandler(repo)

	// chi でルーティング
	r := router.NewRouter(h)

	log.Println("server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
