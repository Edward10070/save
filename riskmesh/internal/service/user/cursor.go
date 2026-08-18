package user

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

type listCursor struct {
	CreatedAt time.Time `json:"createdAt"`
	UserID    string    `json:"userId"`
}

func encodeCursor(value listCursor) string {
	data, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(value string) (listCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return listCursor{}, fmt.Errorf("invalid cursor: %w", err)
	}
	var cursor listCursor
	if err := json.Unmarshal(data, &cursor); err != nil || cursor.UserID == "" || cursor.CreatedAt.IsZero() {
		return listCursor{}, fmt.Errorf("invalid cursor")
	}
	return cursor, nil
}
