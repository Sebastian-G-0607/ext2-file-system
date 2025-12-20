package commands

import (
	// global "Backend/global"
	// structures "Backend/structures"
	// utils "Backend/utils"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type mkfileCommand struct {
	path string
	r    bool
	size int	
}

func ParseMkfileCommand(parts []string) (string, error) {
	commandParams := &mkfileCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`-path="[^"]+"|-path=[^\s]+|-size=\d+|-r`)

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
		key := strings.ToLower(kv[0])
		var value string
		if len(kv) == 2 {
			value = kv[1]
		}

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch key {
			case "-path":
				if value == "" {
					return "", errors.New("path cannot be empty")
				}
				commandParams.path = value
			case "-r":
				if value != "" {
					return "", errors.New("parameter -r does not accept a value")
				}
				commandParams.r = true
			case "-size":
				size, err := strconv.Atoi(value)
				if err != nil || size < 0 {
					return "", errors.New("size must be a non-negative integer")
				}
				commandParams.size = size
			default:
				return "", fmt.Errorf("unknown parameter: %s", key)
		}
	}

	if commandParams.path == "" {
		return "", errors.New("path is required")
	}

	if commandParams.size == 0 {
		commandParams.size = 0
	}

	// name, err := try_MkfileCommand(commandParams)
	// if err != nil {
	// 	return "", err
	// }

	return "mkfile -> file created successfully", nil
}

// Función ficticia para crear el archivo (debe ser implementada)
// func try_MkfileCommand(mkfile *mkfileCommand) (string, error) {
// 	// verificar que el usuario logueado sea el root
// 	if global.CurrentUser.Username != "root" && global.CurrentUser.Uid != 1 {
// 		return "", errors.New("only the root user can create groups")
// 	}

// 	// obtener los directorios padre y el nombre del archivo
// 	parentDirectory, fileName, err := utils.GetParentAndDestination(mkfile.path)
// 	if err != nil {
// 		return "", err
// 	}

// 	// obtener el inodo del archivo users.txt
// 	index, inode, err := utils.GetInodeByPath(global.CurrentUser.DiskName, "/users.txt", global.CurrentUser.PartitionId)
// 	if err != nil {
// 		return "", err
// 	}

// 	// ruta absoluta del disco
// 	diskPath, err := utils.GetPathOfDisk(global.CurrentUser.DiskName)
// 	if err != nil {
// 		return "", err
// 	}

// 	// obtener la estructura partición montada
// 	partition, _, err := global.GetMountedPartition(global.CurrentUser.PartitionId)
// 	if err != nil {
// 		return "", err
// 	}

// 	// obtener el superbloque de la partición
// 	var sb structures.SuperBlock
// 	err = sb.ReadFromFile(diskPath, int64(partition.Part_start))
// 	if err != nil {
// 		return "", err
// 	}
	
// 	// Generar el contenido del archivo si no se proporcionó
// 	content := fillContent(mkfile.size)

// 	fmt.Println(index, inode, fileName)

// 	// Crear el archivo
// 	// err = createFile(mkfile.path, mkfile.size, content, partitionSuperblock, partitionPath, mountedPartition)
// 	// if err != nil {
// 	// 	err = fmt.Errorf("error al crear el archivo: %w", err)
// 	// }

// 	return content, nil
// }

func fillContent(size int) string {
	content := ""
	for len(content) < size {
		content += "0123456789"
	}
	return content[:size] // Recorta la cadena al tamaño exacto
}