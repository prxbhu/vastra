package models

import (
	"database/sql"
	"errors"
	"time"
	"vastra/db"
	"vastra/utils"
)

type User struct {
	ID            int64      `json:"id"`
	Username      string     `json:"username" binding:"required"`
	Email         string     `json:"email" binding:"required"`
	Password      string     `json:"password,omitempty" binding:"required"`
	PasswordHash  string     `json:"-"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Bio           string     `json:"bio"`
	ProfilePicURL string     `json:"profile_pic_url"`
	City          string     `json:"city"`
	State         string     `json:"state"`
	Country       string     `json:"country"`
	Weight        float64    `json:"weight"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`
}

func (u *User) Save() error {
	query := `
	INSERT INTO users(username, email, password_hash, first_name, last_name, bio, profile_pic_url, city, state, country, weight)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}

	result, err := stmt.Exec(u.Username, u.Email, hashedPassword, u.FirstName, u.LastName, u.Bio, u.ProfilePicURL, u.City, u.State, u.Country, u.Weight)
	if err != nil {
		return err
	}
	u.ID, err = result.LastInsertId()
	return err
}

func (u *User) ValidateCredentials() error {
	query := "SELECT id, password_hash FROM users WHERE email = ?"
	row := db.DB.QueryRow(query, u.Email)

	var retrievedPassword string
	err := row.Scan(&u.ID, &retrievedPassword)
	if err != nil {
		return errors.New("credentials invalid")
	}

	isPasswordValid := utils.CheckPasswordHash(u.Password, retrievedPassword)
	if !isPasswordValid {
		return errors.New("wrong password")
	}

	return nil
}

func GetUserByID(id int64) (*User, error) {
	query := `SELECT id, username, email, first_name, last_name, bio, profile_pic_url, city, state, country, weight, created_at, updated_at FROM users WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var user User
	var firstName, lastName, bio, profilePicURL, city, state, country sql.NullString
	var weight sql.NullFloat64
	var updatedAt sql.NullTime

	err := row.Scan(&user.ID, &user.Username, &user.Email, &firstName, &lastName, &bio, &profilePicURL, &city, &state, &country, &weight, &user.CreatedAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	user.FirstName = firstName.String
	user.LastName = lastName.String
	user.Bio = bio.String
	user.ProfilePicURL = profilePicURL.String
	user.City = city.String
	user.State = state.String
	user.Country = country.String
	if weight.Valid {
		user.Weight = weight.Float64
	}
	if updatedAt.Valid {
		user.UpdatedAt = &updatedAt.Time
	}

	return &user, nil
}

func (u *User) UpdateProfile() error {
	query := `
	UPDATE users
	SET first_name = ?, last_name = ?, bio = ?, profile_pic_url = ?, city = ?, state = ?, country = ?, weight = ?, updated_at = CURRENT_TIMESTAMP
	WHERE id = ?
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(u.FirstName, u.LastName, u.Bio, u.ProfilePicURL, u.City, u.State, u.Country, u.Weight, u.ID)
	return err
}
