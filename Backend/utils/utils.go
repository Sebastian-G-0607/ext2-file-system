package utils

import (
	"errors"
	"os"
	"strings"
)

// prefijo para todos los nombres de los discos
var prefixDiskName = "VIDIC-"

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

func MakeFileName() (string, string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}

	// obtener y actualizar el caracter actual para el nombre del disco
	char, err := IncChar()
	if err != nil {
		return "", "", err
	}

	var diskName = prefixDiskName + char + ".mia"
	var diskPath string = wd + "/disks/" + prefixDiskName + char + ".mia"

	return diskName, diskPath, nil
}

func GetPathOfDisk(diskName string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	diskPath := wd + "/disks/" + diskName

	return diskPath, nil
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

func GetLetterFromDisk(path string) (string, error) {
	// Si viene una ruta completa, nos quedamos solo con el nombre del archivo
	parts := strings.Split(path, "/")
	filename := parts[len(parts)-1]

	if !strings.HasPrefix(filename, prefixDiskName) || !strings.HasSuffix(filename, ".mia") {
		return "", errors.New("invalid disk name format")
	}

	// Extraer la letra: VIDIC-A.mia -> A
	letter := strings.TrimPrefix(filename, prefixDiskName)
	letter = strings.TrimSuffix(letter, ".mia")

	if len(letter) == 0 {
		return "", errors.New("could not extract letter from disk name")
	}

	return letter, nil
}

// GetAllDisksInDirectory obtiene todos los archivos .mia del directorio disks/
func GetAllDisksInDirectory() ([]string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	disksPath := wd + "/disks/"

	// Leer el directorio
	files, err := os.ReadDir(disksPath)
	if err != nil {
		return nil, err
	}

	var diskNames []string

	// Filtrar solo archivos .mia
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".mia") {
			diskNames = append(diskNames, file.Name())
		}
	}

	return diskNames, nil
}
