package commands

import (
	global "Backend/global"
	structures "Backend/structures"
	utils "Backend/utils"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type mkdirCommand struct {
	path string
	p    bool
}

func ParseMkdirCommand(parts []string) (string, error) {
	commandParams := &mkdirCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-path="[^"]+"|-path=[^\s]+|-p`)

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
		case "-p":
			if value != "" {
				return "", errors.New("parameter -p does not accept a value")
			}
			commandParams.p = true
		default:
			return "", fmt.Errorf("unknown parameter: %s", key)
		}
	}

	if commandParams.path == "" {
		return "", errors.New("path is required")
	}

	if global.CurrentUser.DiskName == "" || global.CurrentUser.PartitionId == "" || global.CurrentUser.Username == "" {
		return "", errors.New("no user is currently logged in")
	}

	name, err := try_MkdirCommand(commandParams)
	if err != nil {
		return "", err
	}

	return "mkdir -> directory " + name + " created successfully", nil
}

func try_MkdirCommand(mkdir *mkdirCommand) (string, error) {
	if mkdir.p {
		// verificar si el directorio ya existe
		inodeIndex, _, err := utils.GetInodeByPath(global.CurrentUser.DiskName, mkdir.path, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}

		if inodeIndex != -1 {
			return "", errors.New("directory already exists: " + mkdir.path)
		}

		// verificar si el directorio padre existe
		parent, _, err := utils.GetParentPathAndDestination(mkdir.path)
		if err != nil {
			return "", err
		}

		inodeIndex, _, err = utils.GetInodeByPath(global.CurrentUser.DiskName, parent, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}

		// si no existe el directorio padre, crear los padres necesarios
		if inodeIndex == -1 {
			// dividir la ruta en partes
			parentFolders, dest, err := utils.GetParentAndDestination(mkdir.path)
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

			var sb structures.SuperBlock
			err = sb.ReadFromFile(diskPath, int64(partition.Part_start))
			if err != nil {
				return "", err
			}

			newDir, err := CreateParentDirectories(parentFolders, dest, &sb, diskPath, partition)
			
			if err != nil {
				return "", err
			}
			return newDir, nil
		}

		// si existe el padre, solo se crea normalmente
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
	
		inodeIndex, _, err = utils.GetInodeByPath(global.CurrentUser.DiskName, mkdir.path, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}
		if inodeIndex != -1 {
			return "", errors.New("directory already exists: " + mkdir.path)
		}
	
		// Crear el directorio
		newDir, err := createDirectory(mkdir.path, &sb, diskPath, partition)
		if err != nil {
			return "", err
		}
		return newDir, nil

	} else {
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
	
		inodeIndex, _, err := utils.GetInodeByPath(global.CurrentUser.DiskName, mkdir.path, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}
		if inodeIndex != -1 {
			return "", errors.New("directory already exists: " + mkdir.path)
		}
	
		// Crear el directorio
		newDir, err := createDirectory(mkdir.path, &sb, diskPath, partition)
		if err != nil {
			return "", err
		}
		return newDir, nil
	}
}

func createDirectory(dirPath string, sb *structures.SuperBlock, partitionPath string, mountedPartition *structures.Partition) (string, error) {
	parentDir, destDir, err := utils.GetParentPathAndDestination(dirPath)
	if err != nil {
		return "", err
	}

	if len(destDir) > 12 {
		return "", errors.New("directory name exceeds 12 characters")
	}

	// buscar el inodo del directorio padre
	inodeIndex, inode, err := utils.GetInodeByPath(global.CurrentUser.DiskName, parentDir, global.CurrentUser.PartitionId)
	if err != nil {
		return "", err
	}
	
	if inodeIndex == -1 {
		return "", errors.New("no such directory: " + parentDir)
	}

	// primero, validar si el usuario es el dueño de la carpeta padre
	if inode.I_uid != global.CurrentUser.Uid {
		// si no es el dueño, validar si pertenece al mismo grupo
		if inode.I_gid == global.CurrentUser.Gid {
			if inode.I_perm[1] != '2' && inode.I_perm[1] != '3' && inode.I_perm[1] != '6' && inode.I_perm[1] != '7' { // permisos de escritura
				return "", fmt.Errorf("permission denied to write in folder '%s'", parentDir)
			}
		} else {
			// validar el permiso de otros
			if inode.I_perm[2] != '2' && inode.I_perm[2] != '3' && inode.I_perm[2] != '6' && inode.I_perm[2] != '7' { // permisos de escritura
				return "", fmt.Errorf("permission denied to write in folder '%s'", parentDir)
			}		
		}
	} else {
		if inode.I_perm[0] != '2' && inode.I_perm[0] != '3' && inode.I_perm[0] != '6' && inode.I_perm[0] != '7' {
			return "", fmt.Errorf("permission denied to write in folder '%s'", parentDir)
		}
	}


	// recorrer los bloques libres y asignar uno al nuevo directorio
	for i, blockIndex := range inode.I_block {
		if blockIndex == -1 {
			// el actual puntero del inodo ahora apunta a un nuevo bloque de carpetas
			inode.I_block[i] = sb.S_blocks_count
			inode.WriteToFile(partitionPath, int64(sb.S_inode_start + sb.S_inode_s*int32(inodeIndex)))

			// crear un nuevo bloque de carpeta
			newFolderBlock := &structures.Folderblock{
				B_content: [4]structures.Foldercontent{
					{B_name: [12]byte{'-'}, B_inodo: sb.S_inodes_count},  // nuevo directorio
					{B_name: [12]byte{'-'}, B_inodo: -1},  // directorio padre
					{B_name: [12]byte{'-'}, B_inodo: -1}, // apuntador 1
					{B_name: [12]byte{'-'}, B_inodo: -1}, // apuntador 2
				},
			}
			copy(newFolderBlock.B_content[0].B_name[:], []byte(destDir))

			// actualizar el bitmap de bloques
			err = sb.IncreaseBlock(partitionPath)
			if err != nil {
				return "", err
			}

			// serializar el bloque de carpeta
			err = newFolderBlock.WriteToFile(partitionPath, int64(sb.S_first_blo))
			if err != nil {
				return "", err
			}

			// actualizar el superbloque
			sb.S_blocks_count++
			sb.S_free_blocks_count--
			sb.S_first_blo += sb.S_block_s

			// nuevo inodo
			newInode := &structures.Inode{
				I_uid:   global.CurrentUser.Uid,
				I_gid:   global.CurrentUser.Gid,
				I_s:     0,
				I_atime: float32(time.Now().Unix()),
				I_ctime: float32(time.Now().Unix()),
				I_mtime: float32(time.Now().Unix()),
				I_block: [15]int32{sb.S_blocks_count, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
				I_type:  [1]byte{'0'}, // tipo carpeta
				I_perm:  [3]byte{'6', '6', '4'},
			}

			// serializar el inodo
			err := newInode.WriteToFile(partitionPath, int64(sb.S_first_ino))
			if err != nil {
				return "", err
			}

			// actualizar el bitmap de inodos
			err = sb.IncreaseInode(partitionPath)
			if err != nil {
				return "", err
			}

			// actualizar el superbloque
			sb.S_inodes_count++
			sb.S_free_inodes_count--
			sb.S_first_ino += sb.S_inode_s

			// creamos el bloque del Inodo
			newBlock := &structures.Folderblock{
				B_content: [4]structures.Foldercontent{
					{B_name: [12]byte{'.'}, B_inodo: newFolderBlock.B_content[0].B_inodo},      // directorio actual
					{B_name: [12]byte{'.', '.'}, B_inodo: int32(inodeIndex)}, // directorio padre
					{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 1
					{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 2
				},
			}

			// actualizar el bitmap de bloques
			err = sb.IncreaseBlock(partitionPath)
			if err != nil {
				return "", err
			}

			// serializar el bloque de carpeta
			err = newBlock.WriteToFile(partitionPath, int64(sb.S_first_blo))
			if err != nil {
				return "", err
			}

			// actualizar el superbloque
			sb.S_blocks_count++
			sb.S_free_blocks_count--
			sb.S_first_blo += sb.S_block_s

			// Serializar el superbloque
			err = sb.WriteToFile(partitionPath, int64(mountedPartition.Part_start))
			if err != nil {
				return "", fmt.Errorf("error writing superblock to file: %w", err)
			}
			return dirPath, nil
		}

		if i >= 12 {
			return "", errors.New("no enough space to create new directory")
		}

		folderBlock := structures.Folderblock{}
		err := folderBlock.ReadFromFile(partitionPath, int64(sb.S_block_start+sb.S_block_s*blockIndex))
		if err != nil {
			return "", err
		}

		// buscar un espacio libre en el bloque de carpetas
		for indexContent := 0; indexContent < len(folderBlock.B_content); indexContent++ {
			content := folderBlock.B_content[indexContent]

			if content.B_inodo == -1 {
				// espacio libre encontrado, asignar nuevo inodo
				
				content.B_inodo = sb.S_inodes_count // debería ser 2
				copy(content.B_name[:], []byte(destDir))

				folderBlock.B_content[indexContent] = content

				folderBlock.WriteToFile(partitionPath, int64(sb.S_block_start+sb.S_block_s*blockIndex))

				newInode := &structures.Inode{
					I_uid:   global.CurrentUser.Uid,
					I_gid:   global.CurrentUser.Gid,
					I_s:     0,
					I_atime: float32(time.Now().Unix()),
					I_ctime: float32(time.Now().Unix()),
					I_mtime: float32(time.Now().Unix()),
					I_block: [15]int32{sb.S_blocks_count, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1}, // debería ser 2 también el conteo
					I_type:  [1]byte{'0'}, // tipo carpeta
					I_perm:  [3]byte{'6', '6', '4'},
				}

				// serializar el inodo raíz
				err := newInode.WriteToFile(partitionPath, int64(sb.S_first_ino))
				if err != nil {
					return "", err
				}

				// actualizar el bitmap de inodos
				err = sb.IncreaseInode(partitionPath)
				if err != nil {
					return "", err
				}

				// actualizar el superbloque
				sb.S_inodes_count++
				sb.S_free_inodes_count--
				sb.S_first_ino += sb.S_inode_s

				newBlock := &structures.Folderblock{
					B_content: [4]structures.Foldercontent{
						{B_name: [12]byte{'.'}, B_inodo: content.B_inodo},      // directorio actual
						{B_name: [12]byte{'.', '.'}, B_inodo: int32(inodeIndex)}, // directorio padre
						{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 1
						{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 2
					},
				}

				// actualizar el bitmap de bloques
				err = sb.IncreaseBlock(partitionPath)
				if err != nil {
					return "", err
				}

				// serializar el bloque de carpeta raíz
				err = newBlock.WriteToFile(partitionPath, int64(sb.S_first_blo))
				if err != nil {
					return "", err
				}

				// actualizar el superbloque
				sb.S_blocks_count++
				sb.S_free_blocks_count--
				sb.S_first_blo += sb.S_block_s

				// Serializar el superbloque
				err = sb.WriteToFile(partitionPath, int64(mountedPartition.Part_start))
				if err != nil {
					return "", fmt.Errorf("error writing superblock to file: %w", err)
				}
				return dirPath, nil
			}
		}
	}
	return "", errors.New("no enough space to create new directory")
}

func CreateParentDirectories(parents []string, dest string, sb *structures.SuperBlock, partitionPath string, mountedPartition *structures.Partition) (string, error) {
	var existingParents int

	for i := range parents {
		// formatear la ruta con ese nombre
		currentPath := utils.FormatDirectoryPath(parents[:i+1])

		// verificar si el directorio ya existe
		inodeIndex, _, err := utils.GetInodeByPath(global.CurrentUser.DiskName, currentPath, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}
		if inodeIndex != -1 {
			existingParents = i + 1
		}
	}

	existingPath := utils.FormatDirectoryPath(parents[:existingParents])
	pendingParents := parents[existingParents:]
	if dest != "" {
		pendingParents = append(pendingParents, dest)
	}

	if existingPath == "/" {
		existingPath = ""
	}

	for _, folderName := range pendingParents {
		// crear el directorio
		newDirPath := existingPath + "/" + folderName
		_, err := createDirectory(newDirPath, sb, partitionPath, mountedPartition)
		if err != nil {
			return "", err
		}
		existingPath = newDirPath
	}


	return existingPath, nil
}