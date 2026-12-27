package repository

import (
	"sync"

	"github.com/ieyoukan/go-simple-cms/internal/data"
	"github.com/ieyoukan/go-simple-cms/internal/model"
)

// ArticleRepository は記事の保存・取得を担当します。
// 今はメモリ上に保持するだけです（後で DB に差し替えやすいよう分離しています）。
type ArticleRepository struct {
	mu       sync.RWMutex
	articles map[int]*model.Article
	nextID   int
}

func NewArticleRepository() *ArticleRepository {
	articles := make(map[int]*model.Article, len(data.Articles))
	maxID := 0
	for _, a := range data.Articles {
		articles[a.ID] = a
		if maxID < a.ID {
			maxID = a.ID
		}
	}

	return &ArticleRepository{
		articles: articles,
		nextID:   maxID + 1,
	}
}

// Save は記事を保存し、割り当てた ID を返します。
func (r *ArticleRepository) Save(a *model.Article) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	a.ID = r.nextID
	r.nextID++
	r.articles[a.ID] = a
	return a.ID
}

// FindAll は全記事を返します。
func (r *ArticleRepository) FindAll() []*model.Article {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*model.Article, 0, len(r.articles))
	for _, a := range r.articles {
		list = append(list, a)
	}
	return list
}

// FindByID は ID 指定で1記事を取得します。見つからなければ ok=false を返します。
func (r *ArticleRepository) FindByID(id int) (*model.Article, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	a, ok := r.articles[id]
	return a, ok
}
