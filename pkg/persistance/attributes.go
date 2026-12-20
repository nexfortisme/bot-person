package persistance

import (
	attribute "main/pkg/persistance/eums"

	"zombiezen.com/go/sqlite"
)

func GetUserAttribute(userID string, key attribute.Attribute) (string, error) {
	// Older databases may have multiple records for a previously empty value.
	var row UserAttribute
	err := RunQuery(`SELECT ID, UserId, Attribute, Value FROM UserAttributes
		WHERE UserId = ? AND Attribute = ? ORDER BY ID DESC LIMIT 1`, &row, userID, key.String())
	return row.Value, err
}

func SetUserAttribute(userID string, key attribute.Attribute, value string) error {
	return withUserTransaction(func(db *sqlite.Conn) error {
		err := runQuery(db, `UPDATE UserAttributes SET Value = ? WHERE UserId = ? AND Attribute = ?`,
			nil, value, userID, key.String())
		if err != nil || db.Changes() > 0 {
			return err
		}
		return runQuery(db, `INSERT INTO UserAttributes (UserId, Attribute, Value) VALUES (?, ?, ?)`,
			nil, userID, key.String(), value)
	})
}
