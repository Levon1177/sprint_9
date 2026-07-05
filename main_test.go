package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// Проверка обычного случая
	size := 100
	data := generateRandomElements(size)

	if len(data) != size {
		t.Errorf("ожидалась длина %d, получена %d", size, len(data))
	}

	for _, v := range data {
		if v < 0 {
			t.Errorf("ожидалось положительное число, получено %d", v)
		}
	}

	// Проверка случая с нулевым размером
	dataZero := generateRandomElements(0)
	if len(dataZero) != 0 {
		t.Errorf("ожидался пустой слайс, получена длина %d", len(dataZero))
	}

	// Проверка случая с отрицательным размером
	dataNegative := generateRandomElements(-10)
	if len(dataNegative) != 0 {
		t.Errorf("ожидался пустой слайс, получена длина %d", len(dataNegative))
	}
}

func TestMaximum(t *testing.T) {
	data := []int{3, 7, 2, 9, 4}
	res := maximum(data)
	exp := 9

	if res != exp {
		t.Errorf("ожидался максимум %d, получен %d", exp, res)
	}

	singleData := []int{5}
	resSingle := maximum(singleData)
	expSingle := 5

	if resSingle != expSingle {
		t.Errorf("ожидался максимум %d, получен %d", expSingle, resSingle)
	}

	emptyData := []int{}
	resEmpty := maximum(emptyData)
	expEmpty := 0

	if resEmpty != expEmpty {
		t.Errorf("ожидался максимум %d, получен %d", expEmpty, resEmpty)
	}

	sameData := []int{4, 4, 4, 4}
	resSame := maximum(sameData)
	expSame := 4

	if resSame != expSame {
		t.Errorf("ожидался максимум %d, получен %d", expSame, resSame)
	}

	maxFirstData := []int{10, 1, 2, 3}
	resMaxFirst := maximum(maxFirstData)
	expMaxFirst := 10

	if resMaxFirst != expMaxFirst {
		t.Errorf("ожидался максимум %d, получен %d", expMaxFirst, resMaxFirst)
	}
}

func TestMaxChunks(t *testing.T) {
	// Проверка обычного случая (размер больше CHUNKS, делится без остатка)
	data := generateRandomElements(1000)
	res := maxChunks(data)
	exp := maximum(data)

	if res != exp {
		t.Errorf("ожидался максимум %d, получен %d", exp, res)
	}

	// Проверка пустого слайса
	emptyData := []int{}
	resEmpty := maxChunks(emptyData)
	expEmpty := 0

	if resEmpty != expEmpty {
		t.Errorf("ожидался максимум %d, получен %d", expEmpty, resEmpty)
	}

	// Проверка слайса меньше CHUNKS (например, 3 элемента при CHUNKS = 8)
	smallData := []int{5, 12, 3}
	resSmall := maxChunks(smallData)
	expSmall := 12

	if resSmall != expSmall {
		t.Errorf("ожидался максимум %d, получен %d", expSmall, resSmall)
	}

	// Проверка слайса с одним элементом
	singleData := []int{42}
	resSingle := maxChunks(singleData)
	expSingle := 42

	if resSingle != expSingle {
		t.Errorf("ожидался максимум %d, получен %d", expSingle, resSingle)
	}

	// Проверка деления с остатком (19 не делится на 8 нацело)
	remainderData := generateRandomElements(19)
	resRemainder := maxChunks(remainderData)
	expRemainder := maximum(remainderData)

	if resRemainder != expRemainder {
		t.Errorf("ожидался максимум %d, получен %d", expRemainder, resRemainder)
	}

	// Проверка, что максимум находится именно в "хвосте" последнего чанка
	tailData := make([]int, 19)
	for i := range tailData {
		tailData[i] = i
	}
	tailData[18] = 1000 // максимум специально в последнем, "лишнем" элементе

	resTail := maxChunks(tailData)
	expTail := 1000

	if resTail != expTail {
		t.Errorf("ожидался максимум %d, получен %d", expTail, resTail)
	}
}
