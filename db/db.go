package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic("Could not connect to db")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	// Enable foreign keys for SQLite
	_, err = DB.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		panic("Could not enable foreign keys")
	}

	createTables()
}

func createTables() {
	tables := []struct {
		name string
		stmt string
	}{
		{
			name: "users",
			stmt: `
			CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT UNIQUE NOT NULL,
				email TEXT UNIQUE NOT NULL,
				password_hash TEXT NOT NULL,
				first_name TEXT,
				last_name TEXT,
				bio TEXT,
				profile_pic_url TEXT,
				city TEXT,
				state TEXT,
				country TEXT,
				weight REAL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME
			)`,
		},
		{
			name: "subscriptions",
			stmt: `
			CREATE TABLE IF NOT EXISTS subscriptions (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER UNIQUE,
				tier TEXT DEFAULT 'Free' CHECK(tier IN ('Free', 'Premium_Monthly', 'Premium_Annual')),
				status TEXT DEFAULT 'Active' CHECK(status IN ('Active', 'Canceled', 'Past_Due')),
				billing_cycle_start DATETIME,
				billing_cycle_end DATETIME,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "bikes",
			stmt: `
			CREATE TABLE IF NOT EXISTS bikes (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				brand TEXT,
				model TEXT,
				year INTEGER,
				nickname TEXT,
				weight REAL,
				total_distance REAL DEFAULT 0,
				is_primary INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "activities",
			stmt: `
			CREATE TABLE IF NOT EXISTS activities (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				bike_id INTEGER,
				name TEXT NOT NULL,
				description TEXT,
				type TEXT NOT NULL CHECK(type IN ('Ride', 'EBikeRide', 'MotorcycleRide', 'VirtualRide')),
				distance REAL,
				moving_time INTEGER,
				elapsed_time INTEGER,
				total_elevation_gain REAL,
				average_speed REAL,
				max_speed REAL,
				start_date DATETIME,
				start_latlng TEXT,
				end_latlng TEXT,
				map_polyline TEXT,
				is_private INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
				FOREIGN KEY(bike_id) REFERENCES bikes(id) ON DELETE SET NULL
			)`,
		},
		{
			name: "routes",
			stmt: `
			CREATE TABLE IF NOT EXISTS routes (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				name TEXT NOT NULL,
				description TEXT,
				distance REAL,
				elevation_gain REAL,
				map_polyline TEXT,
				is_private INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "segments",
			stmt: `
			CREATE TABLE IF NOT EXISTS segments (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				distance REAL,
				average_grade REAL,
				maximum_grade REAL,
				elevation_high REAL,
				elevation_low REAL,
				start_latlng TEXT,
				end_latlng TEXT,
				map_polyline TEXT,
				is_private INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "segment_efforts",
			stmt: `
			CREATE TABLE IF NOT EXISTS segment_efforts (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				segment_id INTEGER NOT NULL,
				activity_id INTEGER NOT NULL,
				user_id INTEGER NOT NULL,
				elapsed_time INTEGER,
				moving_time INTEGER,
				start_date DATETIME,
				average_heartrate REAL,
				max_heartrate REAL,
				average_watts REAL,
				is_kom INTEGER DEFAULT 0,
				FOREIGN KEY(segment_id) REFERENCES segments(id) ON DELETE CASCADE,
				FOREIGN KEY(activity_id) REFERENCES activities(id) ON DELETE CASCADE,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "clubs",
			stmt: `
			CREATE TABLE IF NOT EXISTS clubs (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				description TEXT,
				city TEXT,
				state TEXT,
				country TEXT,
				is_private INTEGER DEFAULT 0,
				cover_photo_url TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		{
			name: "club_members",
			stmt: `
			CREATE TABLE IF NOT EXISTS club_members (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				club_id INTEGER NOT NULL,
				user_id INTEGER NOT NULL,
				role TEXT DEFAULT 'Member' CHECK(role IN ('Member', 'Admin', 'Owner')),
				joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(club_id) REFERENCES clubs(id) ON DELETE CASCADE,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "followers",
			stmt: `
			CREATE TABLE IF NOT EXISTS followers (
				follower_id INTEGER NOT NULL,
				following_id INTEGER NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				PRIMARY KEY(follower_id, following_id),
				FOREIGN KEY(follower_id) REFERENCES users(id) ON DELETE CASCADE,
				FOREIGN KEY(following_id) REFERENCES users(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "kudos",
			stmt: `
			CREATE TABLE IF NOT EXISTS kudos (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				activity_id INTEGER NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				UNIQUE(user_id, activity_id),
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
				FOREIGN KEY(activity_id) REFERENCES activities(id) ON DELETE CASCADE
			)`,
		},
		{
			name: "comments",
			stmt: `
			CREATE TABLE IF NOT EXISTS comments (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				activity_id INTEGER NOT NULL,
				text TEXT NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
				FOREIGN KEY(activity_id) REFERENCES activities(id) ON DELETE CASCADE
			)`,
		},
	}

	for _, t := range tables {
		_, err := DB.Exec(t.stmt)
		if err != nil {
			panic("could not create " + t.name + " table: " + err.Error())
		}
	}
}
