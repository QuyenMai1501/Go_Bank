package services

import "errors"

func UpdateAccount(oldUsername, newUsername, newPassword string) error {
	accounts, err := LoadAccount()
	if err != nil {
		return err
	}

	found := false
	for i := range accounts {
		if accounts[i].Username == oldUsername {
			accounts[i].Username = newUsername
			accounts[i].Password = newPassword
			found = true
			break
		}
	}

	if !found {
		return errors.New("Tài khoản không tồn tại")
	}

	return SaveAccount(accounts)
}

func Deposit(username string, amount float64) error {
	if amount <= 0 {
		return errors.New("Số tiền phải lớn hơn 0")
	}

	accounts, err := LoadAccount()
	if err != nil {
		return err
	}

	found := false
	for i := range accounts {
		if accounts[i].Username == username {
			accounts[i].Balance += amount
			found = true
			break
		}
	}

	if !found {
		return errors.New("Tài khoản không tồn tại")
	}

	return SaveAccount(accounts)
}

func Withdraw(username string, amount float64) error {
	if amount <= 0 {
		return errors.New("Số tiền phải lớn hơn 0")
	}

	accounts, err := LoadAccount()
	if err != nil {
		return err
	}

	found := false
	for i := range accounts {
		if accounts[i].Username == username {
			if accounts[i].Balance < amount {
				return errors.New("Số dư không đủ")
			}
			accounts[i].Balance -= amount
			found = true
			break
		}
	}

	if !found {
		return errors.New("Tài khoản không tồn tại")
	}

	return SaveAccount(accounts)
}

func Transfer(fromUsername, toUsername string, amount float64) error {
	if amount <= 0 {
		return errors.New("Số tiền phải lớn hơn 0")
	}

	if fromUsername == toUsername {
		return errors.New("Không thể chuyển tiền cho chính mình")
	}

	accounts, err := LoadAccount()
	if err != nil {
		return err
	}

	fromIndex := -1
	toIndex := -1

	for i := range accounts {
		if accounts[i].Username == fromUsername {
			fromIndex = i
		}
		if accounts[i].Username == toUsername {
			toIndex = i
		}
	}

	if toIndex == -1 {
		return errors.New("Tài khoản nhận không tồn tại")
	}

	if accounts[fromIndex].Balance < amount {
		return errors.New("Số dư không đủ")
	}

	accounts[fromIndex].Balance -= amount
	accounts[toIndex].Balance += amount

	return SaveAccount(accounts)
}

func GetBalance(username string) (float64, error) {
	accounts, err := LoadAccount()
	if err != nil {
		return 0, err
	}

	for i := range accounts {
		if accounts[i].Username == username {
			return accounts[i].Balance, nil
		}
	}

	return 0, errors.New("Tài khoản không tồn tại")
}