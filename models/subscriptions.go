package models

import (
	"time"
	"vastra/db"
)

type Subscription struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"user_id"`
	Tier              string     `json:"tier"`
	Status            string     `json:"status"`
	BillingCycleStart *time.Time `json:"billing_cycle_start"`
	BillingCycleEnd   *time.Time `json:"billing_cycle_end"`
	CreatedAt         time.Time  `json:"created_at"`
}

func (s *Subscription) Save() error {
	query := `INSERT INTO subscriptions(user_id, tier, status, billing_cycle_start, billing_cycle_end) VALUES (?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(s.UserID, s.Tier, s.Status, s.BillingCycleStart, s.BillingCycleEnd)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func GetSubscriptionByUserID(userID int64) (*Subscription, error) {
	query := `SELECT id, user_id, tier, status, billing_cycle_start, billing_cycle_end, created_at FROM subscriptions WHERE user_id = ?`
	row := db.DB.QueryRow(query, userID)

	var s Subscription
	err := row.Scan(&s.ID, &s.UserID, &s.Tier, &s.Status, &s.BillingCycleStart, &s.BillingCycleEnd, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Subscription) Update() error {
	query := `UPDATE subscriptions SET tier = ?, status = ?, billing_cycle_start = ?, billing_cycle_end = ? WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(s.Tier, s.Status, s.BillingCycleStart, s.BillingCycleEnd, s.ID)
	return err
}
