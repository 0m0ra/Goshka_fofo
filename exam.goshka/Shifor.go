package main

import (
	"fmt"
	"strings"
)

func encryptWord(word string) string {
	if len(word) <= 1 {
		return word
	}

	firstChar := string(word[0])

	rest := word[1:]
	reversedRest := ""

	for i := len(rest) - 1; i >= 0; i-- {
		reversedRest += string(rest[i])
	}

	return firstChar + reversedRest
}

func encryptPhrase(phrase string) string {

	words := strings.Fields(phrase)

	if len(words) == 0 {
		return ""
	}

	encryptedWords := make([]string, len(words))
	for i, word := range words {
		encryptedWords[i] = encryptWord(word)
	}

	return strings.Join(encryptedWords, " ")
}

func main() {
	testPhrases := []string{
		"Pepe Schnele is a legend",
		"Hello World",
		"Go is awesome",
		"The quick brown fox jumps over the lazy dog",
		"А",
		"",
		"Single",
		"Testing",
		"a b c d e",
		"Шифрование работает",
	}

	fmt.Println("=== Тестирование шифратора фраз ===")
	fmt.Println()

	for i, phrase := range testPhrases {
		fmt.Printf("Тест #%d:\n", i+1)
		fmt.Printf("  Исходная фраза:  \"%s\"\n", phrase)

		encrypted := encryptPhrase(phrase)
		fmt.Printf("  Зашифрованная:   \"%s\"\n", encrypted)

		if phrase != "" {
			words := strings.Fields(phrase)
			fmt.Printf("  Разбивка на слова: %v\n", words)

			if len(words) > 0 {
				fmt.Printf("  Пример шифрования первого слова:\n")
				fmt.Printf("    \"%s\" -> \"%s\"\n", words[0], encryptWord(words[0]))
				if len(words[0]) > 1 {
					fmt.Printf("    (первый символ: '%c', остальные реверсированы)\n", words[0][0])
				}
			}
		}
		fmt.Println()
	}

	fmt.Println("=== Пример из условия задачи ===")
	examplePhrase := "Pepe Schnele is a legend"
	fmt.Printf("Исходная фраза: \"%s\"\n", examplePhrase)
	fmt.Printf("Ожидаемый результат: \"Pepe Selenhc is a ldnege\"\n")
	fmt.Printf("Полученный результат: \"%s\"\n", encryptPhrase(examplePhrase))

	expected := "Pepe Selenhc is a ldnege"
	actual := encryptPhrase(examplePhrase)
	if actual == expected {
		fmt.Println("✓ Результат совпадает с ожидаемым!")
	} else {
		fmt.Printf("✗ Ошибка! Ожидалось: %s\n", expected)
		fmt.Printf("           Получено: %s\n", actual)
	}

	fmt.Println()

	fmt.Println("=== Детальные примеры шифрования отдельных слов ===")
	testWords := []string{"Schnele", "legend", "Hello", "World", "Go", "is"}

	for _, word := range testWords {
		encrypted := encryptWord(word)
		fmt.Printf("  \"%s\" -> \"%s\"", word, encrypted)

		if len(word) > 1 {
			fmt.Printf("  (первый символ: '%c', остальное: \"%s\" -> реверс: \"%s\")",
				word[0], word[1:], reverseString(word[1:]))
		}
		fmt.Println()
	}
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
