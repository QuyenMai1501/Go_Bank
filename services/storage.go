package services

import (
	"Bank/models"
	"encoding/json"
	"os"
)

const dataFile = "data/users.json"

func LoadAccount() ([]models.Account, error) {
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return []models.Account{}, nil
	}

	bytes, _ := os.ReadFile(dataFile)

	var accounts []models.Account
	err := json.Unmarshal(bytes, &accounts)
	return accounts, err
}

func SaveAccount(accounts []models.Account) error {
	bytes, _ := json.Marshal(accounts)
	return os.WriteFile(dataFile, bytes, 0777)
}