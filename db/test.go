package db

import "database/sql"

type Test struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Ans     int    `json:"ans"`
}

func GetTestByID(id int) (*Test, error) {
	row := DB.QueryRow("SELECT id, title, content, ans FROM test WHERE id = ?", id)

	var t Test
	err := row.Scan(&t.ID, &t.Title, &t.Content, &t.Ans)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}
