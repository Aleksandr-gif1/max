// db/articles.go
package db

import "database/sql"

type Article struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// GetArticleByID получает статью по ID
func GetArticleByID(id int) (*Article, error) {
	row := DB.QueryRow("SELECT id, title, content FROM articles WHERE id = ?", id)

	var a Article
	err := row.Scan(&a.ID, &a.Title, &a.Content)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // или return nil, fmt.Errorf("article not found")
		}
		return nil, err
	}
	return &a, nil
}
