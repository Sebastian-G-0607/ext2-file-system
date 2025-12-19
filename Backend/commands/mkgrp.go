package commands

import (
	global "Backend/global"
	"Backend/structures"
	"Backend/utils"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type MkgrpCommand struct {
	name string
}

func ParseMkgrpCommand(tokens []string) (string, error) {
	commandParams := &MkgrpCommand{}

	args := strings.Join(tokens, " ")
	re := regexp.MustCompile(`(?i)-name="[^"]+"|-name=[^\s]+`)
	matches := re.FindAllString(args, -1)

	if len(matches) != len(tokens) {
		for _, token := range tokens {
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
		key, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch key {
		case "-name":
			if value == "" {
				return "", errors.New("name parameter is required")
			}
			commandParams.name = value
		default:
			return "", fmt.Errorf("unrecognized parameter: %s", key)
		}
	}

	if commandParams.name == "" {
		return "", errors.New("name parameter is required")
	}

	if len(commandParams.name) > 10 {
		return "", errors.New("group name exceeds maximum length of 10 characters")
	}

	res, err := try_MkgrpCommand(commandParams)
	if err != nil {
		return "", err
	}

	return "mkgrp -> group " + res + " created successfully", nil
}

func try_MkgrpCommand(commandParams *MkgrpCommand) (string, error) {
	// verificar que el usuario logueado sea el root
	if global.CurrentUser.Username != "root" && global.CurrentUser.Uid != "1" {
		return "", errors.New("only the root user can create groups")
	}

	// obtener el inodo del archivo users.txt
	index, inode, err := utils.GetInodeByPath(global.CurrentUser.DiskName, "/users.txt", global.CurrentUser.PartitionId)
	if err != nil {
		return "", err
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
	contentFile, err := utils.ReadContentOfInode(diskPath, sb, inode, index)
	if err != nil {
		return "", err
	}

	// verificar si el grupo ya existe
	if GroupExists(contentFile, commandParams.name) {
		return "", errors.New("group already exists")
	}

	// verificar si hay espacio para agregar el nuevo grupo
	newContent := GetLength(contentFile, commandParams.name)
	if newContent > (12 * 64) { // suponer tamaño máximo de 12 bloques de 64 bytes
		return "", errors.New("not enough space in users.txt to add new group")
	}

	// escribir el nuevo grupo en el archivo users.txt
	contentFile, err = AddGroupToUsersFile(contentFile, commandParams.name, diskPath, &inode, index, sb, partition.Part_start)
	if err != nil {
		return "", err
	}

	newC, err := utils.ReadContentOfInode(diskPath, sb, inode, index)
	if err != nil {
		return "", err
	}

	fmt.Println(newC)

	return contentFile, nil
}

func GroupExists(contentFile string, groupName string) bool {
	lines := strings.Split(contentFile, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if len(fields) >= 3 && fields[1] == "G" && fields[2] == groupName {
			return true
		}
	}
	return false
}

func GetNextGroupId(contentFile string) string {
	lines := strings.Split(contentFile, "\n")
	lastId := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if len(fields) >= 2 && fields[1] == "G" {
			id, err := strconv.Atoi(fields[0])
			if err == nil {
				lastId = id
			}
		}
	}
	return strconv.Itoa(lastId + 1)
}

func GetLength(contentFile string, groupName string) int {
	id := GetNextGroupId(contentFile)
	newGroupLine := fmt.Sprintf("%s,G,%s\n", id, groupName)
	return len(contentFile) + len(newGroupLine)
}

func AddGroupToUsersFile(contentFile string, groupName string, diskPath string, inode *structures.Inode, indexI int, sb structures.SuperBlock, partStart int32) (string, error) {
	// obtener el último bloque de contenido
	lastBlock, index, err := inode.LastUsedBlock()
	if err != nil {
		fmt.Println("error getting last used block:", err)
		return "", err
	}

	// leer el bloque desde el disco
	var block structures.Fileblock
	err = block.ReadFromFile(diskPath, int64(sb.S_block_start+sb.S_block_s*int32(lastBlock)))
	if err != nil {
		fmt.Println("error reading last block:", err)
		return "", err
	}

	// obtener el siguiente ID de grupo
	id := GetNextGroupId(contentFile)

	// crear la nueva línea para el grupo
	newGroupLine := fmt.Sprintf("%s,G,%s\n", id, groupName)

	content := string(bytes.TrimRight(block.B_content[:], "\x00"))

	// espacio disponible en el bloque (64 bytes)
	available := 64 - len(content)
	var remaining = newGroupLine

	if available > 0 {
		// caracteres a escribir en este bloque
		toWrite := available
		if toWrite > len(newGroupLine) {
			toWrite = len(newGroupLine)
		}

		// parte que se escribe ahora y resto que queda para siguientes bloques
		writePart := newGroupLine[:toWrite]
		remaining = newGroupLine[toWrite:]

		// construir nuevo contenido del bloque y copiarlo al array fijo
		newContent := content + writePart
		// asegurarse que el contenido no exceda 64 bytes
		if len(newContent) > 64 {
			newContent = newContent[:64]
		}
		// limpiar B_content y copiar
		for i := range block.B_content {
			block.B_content[i] = 0
		}
		copy(block.B_content[:], []byte(newContent))

		// escribir el bloque actualizado en el disco
		writeOffset := int64(sb.S_block_start + sb.S_block_s*int32(lastBlock))
		if err := block.WriteToFile(diskPath, writeOffset); err != nil {
			fmt.Println("error writing block to disk:", err)
			return "", err
		}
	}

	if remaining != "" {
		for remaining != "" {
			index += 1

			var n int
			if len(remaining) > 64 {
				n = 64
			} else {
				n = len(remaining)
			}

			// preparar un bloque vacío y copiar la parte a escribir
			var nb structures.Fileblock
			copy(nb.B_content[:], []byte(remaining[:n]))

			remaining = remaining[n:]
			
			// escribir el nuevo bloque en el disco
			err := nb.WriteToFile(diskPath, int64(sb.S_first_blo))
			if err != nil {
				fmt.Println("error writing new block to disk:", err)
				return "", 	err
			}

			// actualizar el inodo para apuntar al nuevo bloque
			inode.I_block[index] = int32(sb.S_blocks_count)

			err = sb.IncreaseBlock(diskPath)
			if err != nil {
				return "", err
			}

			// Actualizamos el superbloque
			sb.S_blocks_count++
			sb.S_free_blocks_count--
			sb.S_first_blo += sb.S_block_s
		}
	}

	inode.I_mtime = float32(time.Now().Unix())

	err = inode.WriteToFile(diskPath, int64(sb.S_inode_start+sb.S_inode_s*int32(indexI)))
	if err != nil {
		fmt.Println("error writing inode to disk:", err)
		return "", err
	}

	// actualizar el superbloque en el disco
	err = sb.WriteToFile(diskPath, int64(partStart))
	if err != nil {
		fmt.Println("error writing superblock to disk:", err)
		return "", err
	}

	// devolver el resto de la línea que quedó sin escribir
	return groupName, nil
}