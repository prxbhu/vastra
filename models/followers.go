package models

import (
	"time"
	"vastra/db"
)

type Follower struct {
	FollowerID  int64     `json:"follower_id"`
	FollowingID int64     `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

func Follow(followerID, followingID int64) error {
	query := `INSERT INTO followers(follower_id, following_id) VALUES (?, ?)`
	_, err := db.DB.Exec(query, followerID, followingID)
	return err
}

func Unfollow(followerID, followingID int64) error {
	query := `DELETE FROM followers WHERE follower_id = ? AND following_id = ?`
	_, err := db.DB.Exec(query, followerID, followingID)
	return err
}

// GetFollowers returns users who follow the given user
func GetFollowers(userID int64) ([]Follower, error) {
	query := `SELECT follower_id, following_id, created_at FROM followers WHERE following_id = ?`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followers []Follower
	for rows.Next() {
		var f Follower
		err := rows.Scan(&f.FollowerID, &f.FollowingID, &f.CreatedAt)
		if err != nil {
			return nil, err
		}
		followers = append(followers, f)
	}
	return followers, nil
}

// GetFollowing returns users that the given user follows
func GetFollowing(userID int64) ([]Follower, error) {
	query := `SELECT follower_id, following_id, created_at FROM followers WHERE follower_id = ?`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var following []Follower
	for rows.Next() {
		var f Follower
		err := rows.Scan(&f.FollowerID, &f.FollowingID, &f.CreatedAt)
		if err != nil {
			return nil, err
		}
		following = append(following, f)
	}
	return following, nil
}
