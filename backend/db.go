package main

import (
	"database/sql"
	"fmt"
	"strings"

	grocerylists "github.com/NickyBoy89/sorrel/backend/grocery_lists"
	"github.com/NickyBoy89/sorrel/backend/recipes"
)

func initDb(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS menus(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		date TIMESTAMP NOT NULL
	);
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS items(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		menu_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		menu_section TEXT,
		FOREIGN KEY(menu_id) REFERENCES menus(id)
	);
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		display_name TEXT NOT NULL DEFAULT '',
		first_name TEXT NOT NULL DEFAULT '',
		last_name TEXT NOT NULL DEFAULT '',
		is_admin INTEGER NOT NULL DEFAULT 0,
		enrollment_status TEXT NOT NULL DEFAULT 'active',
		consent_accepted_at TIMESTAMP
	);
	`); err != nil {
		return err
	}

	// Older databases only had `display_name`. Add the new columns in place so
	// existing installations keep working without a manual migration step.
	if err := migrateUsersTable(db); err != nil {
		return err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS sessions(
		token TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS notification_subscriptions(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		endpoint TEXT NOT NULL,
		keys_auth TEXT NOT NULL,
		keys_p256dh TEXT NOT NULL,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS shared_menus(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		menu_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		FOREIGN KEY(menu_id) REFERENCES menus(id),
		FOREIGN KEY(user_id) REFERENCES users(id)
	);
	`); err != nil {
		return err
	}

	// Grocery lists
	if err := grocerylists.InitializeDB(db); err != nil {
		return err
	}

	// Recipes
	if err := recipes.InitializedDb(db); err != nil {
		return err
	}

	return nil
}

func migrateUsersTable(db *sql.DB) error {
	columns := []struct {
		name       string
		definition string
	}{
		{"display_name", "TEXT NOT NULL DEFAULT ''"},
		{"first_name", "TEXT NOT NULL DEFAULT ''"},
		{"last_name", "TEXT NOT NULL DEFAULT ''"},
		{"is_admin", "INTEGER NOT NULL DEFAULT 0"},
		{"enrollment_status", "TEXT NOT NULL DEFAULT 'active'"},
		{"consent_accepted_at", "TIMESTAMP"},
	}

	for _, column := range columns {
		exists, err := columnExists(db, "users", column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE users ADD COLUMN %s %s", column.name, column.definition)); err != nil {
			return err
		}
	}

	// Backfill names for users that were created before the onboarding flow.
	rows, err := db.Query("SELECT id, display_name FROM users WHERE first_name = '' AND last_name = '' AND display_name != ''")
	if err != nil {
		return err
	}
	type legacyUser struct {
		id          int
		displayName string
	}
	var legacyUsers []legacyUser
	for rows.Next() {
		var user legacyUser
		if err := rows.Scan(&user.id, &user.displayName); err != nil {
			rows.Close()
			return err
		}
		legacyUsers = append(legacyUsers, user)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, user := range legacyUsers {
		parts := strings.Fields(user.displayName)
		firstName := user.displayName
		lastName := user.displayName
		if len(parts) > 1 {
			lastName = parts[len(parts)-1]
			firstName = strings.Join(parts[:len(parts)-1], " ")
		}
		if _, err := db.Exec(
			"UPDATE users SET first_name = ?, last_name = ? WHERE id = ?",
			firstName,
			lastName,
			user.id,
		); err != nil {
			return err
		}
	}

	// The earliest user becomes the administrator on installations that did not
	// have an admin flag yet.
	if _, err := db.Exec(`UPDATE users
		SET is_admin = 1
		WHERE id = (SELECT MIN(id) FROM users)
			AND NOT EXISTS (SELECT 1 FROM users WHERE is_admin = 1)
			AND EXISTS (SELECT 1 FROM users)`); err != nil {
		return err
	}

	return nil
}

func columnExists(db *sql.DB, tableName, columnName string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull int
		var defaultValue any
		var primaryKey int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, err
		}
		if name == columnName {
			return true, nil
		}
	}
	return false, rows.Err()
}
