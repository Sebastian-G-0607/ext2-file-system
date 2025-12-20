package commands

import (
	global "Backend/global"
	structures "Backend/structures"
	utils "Backend/utils"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type CatCommand struct {
	files []string
}

func ParseCatCommand(parts []string) (string, error) {
	commandParams := &CatCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-file[0-9]=[^\s]+|-file[0-9]="[^"]+"`)

	matches := re.FindAllString(parameters, -1)

	if len(matches) != len(parts) {
		for _, token := range parts {
			if !re.MatchString(token) {
				return "", fmt.Errorf("unrecognized parameter: %s", token)
			}
		}
	}

	for i, match := range matches {
		kv := strings.SplitN(match, "=", 2)

		if len(kv) != 2 {
			return "", fmt.Errorf("invalid parameter format: %s", match)
		}
		param, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		// extraer número de 'fileN' y validar que coincida con el índice (i+1)
		cleaned := strings.TrimSpace(param)
		if strings.HasPrefix(cleaned, "-") {
			cleaned = strings.TrimPrefix(cleaned, "-")
		}

		// buscar dígito en fileN
		reNum := regexp.MustCompile(`(?i)^file(\d+)$`)
		sub := reNum.FindStringSubmatch(cleaned)
		if len(sub) < 2 {
			return "", fmt.Errorf("invalid file parameter name: %s", param)
		}

		num, err := strconv.Atoi(sub[1])
		if err != nil {
			return "", fmt.Errorf("invalid file index in parameter %s: %v", param, err)
		}

		if num != i+1 {
			return "", fmt.Errorf("parameter index mismatch: expected file%d at position %d, got %s", i+1, i, param)
		}

		commandParams.files = append(commandParams.files, value)
	}

	if len(commandParams.files) == 0 {
		return "", errors.New("at least one -fileN parameter is required")
	}

	res, err := try_CatCommand(commandParams)
	if err != nil {
		return "", err
	}

	return res, nil
}

func try_CatCommand(commandParams *CatCommand) (string, error) {
	// validar que haya un usuario logueado
	if !global.IsUserLoggedIn() {
		return "", errors.New("no user is currently logged in")
	}

	// si no hay archivos, retornar error
	if len(commandParams.files) == 0 {
		return "", fmt.Errorf("no files specified for cat command")
	}

	var result strings.Builder

	// para cada archivo, buscar inodo y leer contenido
	for _, filePath := range commandParams.files {
		// se obtiene el inodo según el path
		inodeIndex, inode, err := utils.GetInodeByPath(global.CurrentUser.DiskName, filePath, global.CurrentUser.PartitionId)
		if err != nil {
			return "", fmt.Errorf("error reading file '%s': %v", filePath, err)
		}

		if inodeIndex == -1 {
			return "", fmt.Errorf("error reading file '%s': file does not exist", filePath)
		}

		// primero, validar si el usuario es el dueño del archivo
		if inode.I_uid != global.CurrentUser.Uid {
			// si no es el dueño, validar si pertenece al mismo grupo
			if inode.I_gid == global.CurrentUser.Gid {
				if inode.I_perm[1] < '4' {
					return "", fmt.Errorf("permission denied to read file '%s'", filePath)
				}
			} else {
				// validar el permiso de otros
				if inode.I_perm[2] < '4' {
					return "", fmt.Errorf("permission denied to read file '%s'", filePath)
				}			
			}
		} else { 
			if inode.I_perm[0] < '4' {
				return "", fmt.Errorf("permission denied to read file '%s'", filePath)
			}			
		}

		// ruta absoluta del disco
		diskPath, err := utils.GetPathOfDisk(global.CurrentUser.DiskName)
		if err != nil {
			return "", err
		}

		// obtener la estructura partición montada
		partition, _, err := global.GetMountedPartition(global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}

		// obtener el superbloque de la partición
		var sb structures.SuperBlock
		err = sb.ReadFromFile(diskPath, int64(partition.Part_start))
		if err != nil {
			return "", err
		}
		// leer el contenido del archivo users.txt, recorriendo los bloques del inodo
		contentFile, err := utils.ReadContentOfInode(diskPath, sb, inode, inodeIndex)
		if err != nil {
			return "", err
		}

		result.WriteString(fmt.Sprintln(contentFile))

		err = inode.WriteToFile(diskPath, int64(sb.S_inode_start+int32(inodeIndex)*sb.S_inode_s))
		if err != nil {
			return "", err
		}
	}

	return result.String(), nil
}
