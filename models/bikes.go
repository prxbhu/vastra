package models

import (
	"time"
	"vastra/db"
)

type Bike struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Brand         string    `json:"brand"`
	Model         string    `json:"model"`
	Year          int       `json:"year"`
	Nickname      string    `json:"nickname"`
	Weight        float64   `json:"weight"`
	TotalDistance float64   `json:"total_distance"`
	IsPrimary     bool      `json:"is_primary"`
	CreatedAt     time.Time `json:"created_at"`
}

func (b *Bike) Save() error {
	query := `INSERT INTO bikes(user_id, brand, model, year, nickname, weight, is_primary) VALUES (?, ?, ?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(b.UserID, b.Brand, b.Model, b.Year, b.Nickname, b.Weight, b.IsPrimary)
	if err != nil {
		return err
	}
	b.ID, err = result.LastInsertId()
	return err
}

func GetBikesByUserID(userID int64) ([]Bike, error) {
	query := `SELECT id, user_id, brand, model, year, nickname, weight, total_distance, is_primary, created_at FROM bikes WHERE user_id = ?`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bikes []Bike
	for rows.Next() {
		var b Bike
		err := rows.Scan(&b.ID, &b.UserID, &b.Brand, &b.Model, &b.Year, &b.Nickname, &b.Weight, &b.TotalDistance, &b.IsPrimary, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		bikes = append(bikes, b)
	}
	return bikes, nil
}

func GetBikeByID(id int64) (*Bike, error) {
	query := `SELECT id, user_id, brand, model, year, nickname, weight, total_distance, is_primary, created_at FROM bikes WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var b Bike
	err := row.Scan(&b.ID, &b.UserID, &b.Brand, &b.Model, &b.Year, &b.Nickname, &b.Weight, &b.TotalDistance, &b.IsPrimary, &b.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (b *Bike) Update() error {
	query := `UPDATE bikes SET brand = ?, model = ?, year = ?, nickname = ?, weight = ?, is_primary = ? WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(b.Brand, b.Model, b.Year, b.Nickname, b.Weight, b.IsPrimary, b.ID)
	return err
}

func (b *Bike) Delete() error {
	query := `DELETE FROM bikes WHERE id = ?`
	_, err := db.DB.Exec(query, b.ID)
	return err
}
