package main

import "fmt"

func ExampleMaskCard() {
	fmt.Println(MaskCard("1234567890123456"))
	// Output:
	// 1234 **** **** 3456
}

func ExampleMaskCard_tooShort() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("паника:", r)
		}
	}()
	MaskCard("123")
	// Output:
	// паника: неверный формат карты: длина должна быть 16 символов
}
