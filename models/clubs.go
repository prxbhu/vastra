package models

import (
	"time"
	"vastra/db"
)

type Club struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name" binding:"required"`
	Description   string    `json:"description"`
	City          string    `json:"city"`
	State         string    `json:"state"`
	Country       string    `json:"country"`
	IsPrivate     bool      `json:"is_private"`
	CoverPhotoURL string    `json:"cover_photo_url"`
	CreatedAt     time.Time `json:"created_at"`
}

func (c *Club) Save() error {
	query := `INSERT INTO clubs(name, description, city, state, country, is_private, cover_photo_url) VALUES (?, ?, ?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(c.Name, c.Description, c.City, c.State, c.Country, c.IsPrivate, c.CoverPhotoURL)
	if err != nil {
		return err
	}
	c.ID, err = result.LastInsertId()
	return err
}

func GetAllClubs() ([]Club, error) {
	query := `SELECT id, name, description, city, state, country, is_private, cover_photo_url, created_at FROM clubs WHERE is_private = 0`
	rows, err := db.DB.Query(query)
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

func GetClubByID(id int64) (*Club, error) {
	query := `SELECT id, name, description, city, state, country, is_private, cover_photo_url, created_at FROM clubs WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var c Club
	err := row.Scan(&c.ID, &c.Name, &c.Description, &c.City, &c.State, &c.Country, &c.IsPrivate, &c.CoverPhotoURL, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *Club) Update() error {
	query := `UPDATE clubs SET name = ?, description = ?, city = ?, state = ?, country = ?, is_private = ?, cover_photo_url = ? WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(c.Name, c.Description, c.City, c.State, c.Country, c.IsPrivate, c.CoverPhotoURL, c.ID)
	return err
}

func (c *Club) Delete() error {
	query := `DELETE FROM clubs WHERE id = ?`
	_, err := db.DB.Exec(query, c.ID)
	return err
}
