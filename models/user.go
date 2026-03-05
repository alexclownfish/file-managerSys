package models

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
)

type User struct {
	Password string `json:"password"`
	Role     string `json:"role"`
	Created  string `json:"created"`
}

type UsersData struct {
	Users map[string]User `json:"users"`
}

type FileInfo struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

func HashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func LoadUsers(filename string) (*UsersData, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return &UsersData{Users: make(map[string]User)}, nil
	}
	var users UsersData
	json.Unmarshal(data, &users)
	return &users, nil
}

func SaveUsers(filename string, users *UsersData) error {
	data, _ := json.MarshalIndent(users, "", "  ")
	return os.WriteFile(filename, data, 0644)
}
