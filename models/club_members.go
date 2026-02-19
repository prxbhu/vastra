package models

import (
	"time"
	"vastra/db"
)

type ClubMember struct {
	ID       int64     `json:"id"`
	ClubID   int64     `json:"club_id"`
	UserID   int64     `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

func (cm *ClubMember) Save() error {
	query := `INSERT INTO club_members(club_id, user_id, role) VALUES (?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(cm.ClubID, cm.UserID, cm.Role)
	if err != nil {
		return err
	}
	cm.ID, err = result.LastInsertId()
	return err
}

func GetClubMembers(clubID int64) ([]ClubMember, error) {
	query := `SELECT id, club_id, user_id, role, joined_at FROM club_members WHERE club_id = ?`
	rows, err := db.DB.Query(query, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []ClubMember
	for rows.Next() {
		var cm ClubMember
		err := rows.Scan(&cm.ID, &cm.ClubID, &cm.UserID, &cm.Role, &cm.JoinedAt)
		if err != nil {
			return nil, err
		}
		members = append(members, cm)
	}
	return members, nil
}

func GetUserClubs(userID int64) ([]Club, error) {
	query := `
	SELECT c.id, c.name, c.description, c.city, c.state, c.country, c.is_private, c.cover_photo_url, c.created_at
	FROM clubs c
	INNER JOIN club_members cm ON cm.club_id = c.id
	WHERE cm.user_id = ?
	`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clubs []Club
	for rows.Next() {
		var c Club
		err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.City, &c.State, &c.Country, &c.IsPrivate, &c.CoverPhotoURL, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		clubs = append(clubs, c)
	}
	return clubs, nil
}

func LeaveClub(clubID, userID int64) error {
	query := `DELETE FROM club_members WHERE club_id = ? AND user_id = ?`
	_, err := db.DB.Exec(query, clubID, userID)
	return err
}

func (cm *ClubMember) UpdateRole() error {
	query := `UPDATE club_members SET role = ? WHERE club_id = ? AND user_id = ?`
	_, err := db.DB.Exec(query, cm.Role, cm.ClubID, cm.UserID)
	return err
}
