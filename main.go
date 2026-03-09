package main

import (
	"Bank/services"
	"fmt"
)

func main() {
	fmt.Println("---HỆ THỐNG NGÂN HÀNG---")
	fmt.Println()

	var username, password string
	fmt.Print("Nhập tên đăng nhập: ")
	fmt.Scanln(&username)
	fmt.Print("Nhập mật khẩu: ")
	fmt.Scanln(&password)

	account := services.Login(username, password)
	if account == nil {
		fmt.Println("Đăng nhập thất bại. Vui lòng kiểm tra lại thông tin.")
		return
	}

	fmt.Println("\nĐăng nhập thành công! Xin chào, ", account.Username)

	for {
		fmt.Println("\n===DỊCH VỤ===")
		fmt.Println("1. Xem số dư")
		fmt.Println("2. Nạp tiền")
		fmt.Println("3. Rút tiền")
		fmt.Println("4. Chuyển tiền")
		fmt.Println("5. Cập nhật thông tin cá nhân")
		fmt.Println("6. Đăng xuất")
		fmt.Print("Chọn dịch vụ: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			balance, err := services.GetBalance(account.Username)
			if err != nil {
				fmt.Println("Lỗi: ", err)
			} else {
				fmt.Printf("Số dư hiện tại: %.2f\n", balance)
			}
		case 2:
			var amount float64
			fmt.Print("Nhập số tiền nạp: ")
			fmt.Scanln(&amount)

			err := services.Deposit(account.Username, amount)
			if err != nil {
				fmt.Println("Lỗi: ", err)
			} else {
				fmt.Println("Nạp tiền thành công!")
			}
		case 3:
			var amount float64
			fmt.Print("Nhập số tiền rút: ")
			fmt.Scanln(&amount)

			err := services.Withdraw(account.Username, amount)
			if err != nil {
				fmt.Println("Lỗi: ", err)
			} else {
				fmt.Println("Rút tiền thành công!")
			}
		case 4:
			var toUsername string
			var amount float64
			fmt.Print("Nhập tên tài khoản nhận: ")
			fmt.Scanln(&toUsername)
			fmt.Print("Nhập số tiền chuyển: ")
			fmt.Scanln(&amount)

			err := services.Transfer(account.Username, toUsername, amount)
			if err != nil {
				fmt.Println("Lỗi: ", err)
			} else {
				fmt.Println("Chuyển tiền thành công!")
			}
		case 5:
			var newUsername, newPassword string
			fmt.Print("Nhập username mới: ")
			fmt.Scanln(&newUsername)
			fmt.Print("Nhập password mới: ")
			fmt.Scanln(&newPassword)

			err := services.UpdateAccount(account.Username, newUsername, newPassword)
			if err != nil {
				fmt.Println("Lỗi: ", err)
			} else {
				fmt.Println("Cập nhật thông tin thành công!")
				account.Username = newUsername
				account.Password = newPassword
			}
		case 6:
			fmt.Println("Đăng xuất thành công. Hẹn gặp lại!")
			return
		default:
			fmt.Println("Lựa chọn không hợp lệ. Vui lòng chọn lại.")
		}
	}
}
