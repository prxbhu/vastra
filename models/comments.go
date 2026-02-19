package models

import (
	"time"
	"vastra/db"
)

type Comment struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	ActivityID int64     `json:"activity_id"`
	Text       string    `json:"text" binding:"required"`
	CreatedAt  time.Time `json:"created_at"`
}

func (c *Comment) Save() error {
	query := `INSERT INTO comments(user_id, activity_id, text) VALUES (?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(c.UserID, c.ActivityID, c.Text)
	if err != nil {
		return err
	}
	c.ID, err = result.LastInsertId()
	return err
}

func GetCommentsByActivityID(activityID int64) ([]Comment, error) {
	query := `SELECT id, user_id, activity_id, text, created_at FROM comments WHERE activity_id = ? ORDER BY created_at ASC`
	rows, err := db.DB.Query(query, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err := rows.Scan(&c.ID, &c.UserID, &c.ActivityID, &c.Text, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func DeleteComment(commentID, userID int64) error {
	query := `DELETE FROM comments WHERE id = ? AND user_id = ?`
	_, err := db.DB.Exec(query, commentID, userID)
	return err
}
