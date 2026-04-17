package main

import (
	"fmt"
)

func main() {
	var a, b, c, d string
	fmt.Print("\nВведите номер карты: ")
	fmt.Scan(&a, &b, &c, &d)
	card := a + b + c + d

	fmt.Println(card)

	for len(card) != 16 {
		fmt.Println("Ошибка: неверный формат карты")
		fmt.Print("Введите номер карты: ")
		fmt.Scan(&a, &b, &c, &d)
		card = a + b + c + d
	}

	fmt.Println("Нормализованный номер:", card)
	fmt.Println("Длина: 16 ✓")

	fmt.Println(MaskCard(card)) // вызываем функцию из card.go
	fmt.Print("\nКарта:", a, " **** **** ", d)
}
