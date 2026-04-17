package main

func MaskCard(card string) string {
	if len(card) != 16 {
		panic("неверный формат карты: длина должна быть 16 символов")
	}

	first := card[:4]
	last := card[12:]

	return first + " **** **** " + last
}
