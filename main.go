package main

import (
	"fmt"
)

func main() {
	transactions := usersInput()
	fmt.Println(transactions)
	fmt.Println("Ваш баланс: ", calculateBalance(transactions))
}

func usersInput() []float64 {
	var transactions []float64
	var trans float64

	for {
		fmt.Print("Введите произведенную транзакцию: ")
		fmt.Scan(&trans)
		if trans == 0 {
			break
		}
		transactions = append(transactions, trans)
	}
	return transactions
}

func calculateBalance(transactions []float64) float64 {
	balance := 0.0
	// то что я придумала сама for i := 0; i < len(transactions); i++ {
	// как можно делать
	//for index := range transactions {
	//	balance = balance + transactions[index]
	//}
	//как еще лучше
	for _, value := range transactions {
		balance += value
	}
	return balance
}
