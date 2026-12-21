package persistance

import (
	"context"
	"errors"
	"fmt"

	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func GetUser(userId string) (*User, error) {
	db, err := GetConn(context.Background())
	if err != nil {
		return nil, err
	}
	defer PutConn(db)
	return getUser(db, userId)
}

func getUser(db *sqlite.Conn, userId string) (*User, error) {
	if userId == "" {
		return nil, errors.New("missing user ID")
	}
	const query = `SELECT ID, UserId, Username, ImageTokens, BonusStreak, LastBonus
		FROM Users WHERE UserId = ? ORDER BY ID DESC LIMIT 1`
	var user User
	if err := runQuery(db, query, &user, userId); err != nil {
		return nil, err
	}
	if user.ID == "" {
		// Check again in the INSERT so simultaneous first requests create one account.
		err := runQuery(db, `INSERT INTO Users (UserId, ImageTokens, BonusStreak, LastBonus)
			SELECT ?, 10, 0, '' WHERE NOT EXISTS (SELECT 1 FROM Users WHERE UserId = ?)`, nil, userId, userId)
		if err != nil {
			return nil, err
		}
		if err := runQuery(db, query, &user, userId); err != nil {
			return nil, err
		}
		if user.ID == "" {
			return nil, errors.New("could not create user")
		}
	}
	return &user, nil
}

// Lock before reading balances and use the same connection through commit.
func withUserTransaction(fn func(*sqlite.Conn) error) (err error) {
	db, err := GetConn(context.Background())
	if err != nil {
		return err
	}
	defer PutConn(db)
	end, err := sqlitex.ImmediateTransaction(db)
	if err != nil {
		return err
	}
	defer end(&err)
	return fn(db)
}

func saveBalance(db *sqlite.Conn, user *User) error {
	// ImageTokens is stored as a SQLite REAL. Larger integers can lose tokens to rounding.
	if user.ImageTokens < 0 || user.ImageTokens > 1<<53 {
		return errors.New("invalid token balance")
	}
	err := runQuery(db, `UPDATE Users SET ImageTokens = ?, BonusStreak = ?, LastBonus = ? WHERE ID = ?`,
		nil, user.ImageTokens, user.BonusStreak, user.LastBonus, user.ID)
	if err == nil && db.Changes() != 1 {
		return errors.New("user update failed")
	}
	return err
}

func UpdateUser(updateUser User) bool {

	err := RunQuery("UPDATE users SET Username = ?, ImageTokens = ?, BonusStreak = ?, LastBonus = ? WHERE UserId = ?", nil, updateUser.Username, updateUser.ImageTokens, updateUser.BonusStreak, updateUser.LastBonus, updateUser.UserId)
	if err != nil {
		return false
	}

	return true
}

func GetUserStatsObj(userId string) (*UserStats, error) {
	userStats := UserStats{}

	err := RunQuery("SELECT * FROM userStats WHERE UserId = ?", &userStats, userId)
	if err != nil {
		return nil, fmt.Errorf("get user stats failed: %w", err)
	}

	return &userStats, nil
}

func UpdateUserStats(userStats UserStats) bool {
	err := RunQuery("UPDATE userStats SET InteractionCount = InteractionCount + 1, ChatCount = ?, GoodBotCount = ?, BadBotCount = ?, ImageCount = ?, LootBoxCount = ? WHERE UserId = ?", nil, userStats.ChatCount, userStats.GoodBotCount, userStats.BadBotCount, userStats.ImageCount, userStats.LootBoxCount, userStats.UserId)
	if err != nil {
		return false
	}

	return true
}
