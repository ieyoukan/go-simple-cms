package data

import "github.com/ieyoukan/go-simple-cms/internal/model"

// Articles は初期から入っている静的な記事データです。
var Articles = []*model.Article{
	{
		ID:        1,
		Title:     "Go で CMS を作ってみる",
		Body:      "まずは API を叩いたら記事が返ってくるところから始めます。",
		Author:    "ieyoukan",
		CreatedAt: "2026-12-18",
	},
	{
		ID:        2,
		Title:     "二番目の記事",
		Body:      "これはサンプルデータです。",
		Author:    "ieyoukan",
		CreatedAt: "2026-12-18",
	},
}
