package utils

import (
	"errors"
	"os"
	"strings"
)

func ToBytes(s int, u string) (int, error) {
	switch u {
	case "K":
		return s * 1024, nil
	case "M":
		return s * 1024 * 1024, nil
	default:
		return 0, errors.New("invalid unit")
	}
}

// devuelve el caracter actual y lo incrementa en el archivo current_disk.txt
func IncChar() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	file := dir + "/global/current_disk.txt"

	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}

	// obtener la letra actual (eliminar espacios y saltos de línea)
	currentChar := strings.TrimSpace(string(content))
	if len(currentChar) == 0 {
		return "", errors.New("empty file")
	}

	// obtener el primer carácter
	char := rune(currentChar[0])

	// incrementar el carácter ASCII
	var newChar rune
	if char >= 'A' && char < 'Z' {
		newChar = char + 1
	} else if char == 'Z' {
		newChar = 'A' // volver a A si llegó a Z
	} else {
		return "", errors.New("char is not a valid uppercase letter A-Z")
	}

	// escribir el nuevo carácter en el archivo
	err = os.WriteFile(file, []byte(string(newChar)), 0644)
	if err != nil {
		return "", err
	}

	return currentChar, nil
}
