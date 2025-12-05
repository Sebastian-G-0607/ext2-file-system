package commands

import (
	utils "Backend/utils"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

/*
	-fit = BF -> best fit || FF -> first fit || WF -> worst fit
	-unit = K -> kilobytes || M -> megabytes

	mkdisk -size=100 -unit=K
	mkdisk -size=200
*/

var prefixDiskName = "VIDIC-"

type MkdiskCommand struct {
	size int
	fit  string
	unit string
}

func ParseMkdiskCommand(parts []string) (string, error) {
	commandParams := &MkdiskCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`-size=\d+|-unit=[kKmM]|-fit=[bBfFwW]{2}`)

	matches := re.FindAllString(parameters, -1)

	if len(matches) != len(parts) {
		for _, token := range parts {
			if !re.MatchString(token) {
				return "", fmt.Errorf("unrecognized parameter: %s", token)
			}
		}
	}

	for _, match := range matches {

		kv := strings.SplitN(match, "=", 2)
		if len(kv) != 2 {
			return "", fmt.Errorf("invalid parameter format: %s", match)
		}
		param, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch param {
		case "-size":
			size, err := strconv.Atoi(value)
			if err != nil || size <= 0 {
				return "", errors.New("size must be a positive integer")
			}
			commandParams.size = size

		case "-unit":
			if value != "K" && value != "M" {
				return "", errors.New("unit must be K or M")
			}
			commandParams.unit = strings.ToUpper(value)

		case "-fit":
			value = strings.ToUpper(value)
			if value != "BF" && value != "FF" && value != "WF" {
				return "", errors.New("fit must be BF, FF, or WF")
			}
			commandParams.fit = value

		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	if commandParams.size == 0 {
		return "", errors.New("missing required parameter: -size")
	}

	if commandParams.unit == "" {
		commandParams.unit = "M"
	}

	if commandParams.fit == "" {
		commandParams.fit = "FF"
	}

	diskName, err := try_mkdiskCommand(commandParams)
	if err != nil {
		return "", err
	}

	return "mkdisk: disk was created: " + diskName, nil
}

func try_mkdiskCommand(mkdisk *MkdiskCommand) (string, error) {
	// calcular número de bytes
	sizeBytes, err := utils.ToBytes(mkdisk.size, mkdisk.unit)
	if err != nil {
		fmt.Println("Error converting size:", err)
		return "", err
	}

	// crear archivo de 0's con el tamaño definido
	diskName, err := makeDiskFile(mkdisk, sizeBytes)
	if err != nil {
		fmt.Println("Error creating disk:", err)
		return "", err
	}

	return diskName, nil
}

func makeDiskFile(mkdisk *MkdiskCommand, sizeInBytes int) (string, error) {

	// generar nombre único para el disco
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// obtener y actualizar el caracter actual para el nombre del disco
	char, err := utils.IncChar()
	if err != nil {
		return "", err
	}

	var diskName string = wd + "/disks/" + prefixDiskName + char + ".mia"

	// Crear el archivo binario
	file, err := os.Create(diskName)
	if err != nil {
		fmt.Println("error creating file:", err)
		return "", err
	}
	defer file.Close()

	// escribir en el archivo usando un buffer de 1 MB
	buffer := make([]byte, 1024*1024)
	for sizeInBytes > 0 {
		writeSize := len(buffer)
		if sizeInBytes < writeSize {
			writeSize = sizeInBytes
		}
		if _, err := file.Write(buffer[:writeSize]); err != nil {
			return "", err
		}
		sizeInBytes -= writeSize
	}

	return diskName, nil
}
