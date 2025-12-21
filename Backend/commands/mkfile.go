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
	"time"
)

type mkfileCommand struct {
	path string
	r    bool
	size int	
}

func ParseMkfileCommand(parts []string) (string, error) {
	commandParams := &mkfileCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`-path="[^"]+"|-path=[^\s]+|-size=[+-]?\d+|-r`)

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

	name, err := try_MkfileCommand(commandParams)
	if err != nil {
		return "", err
	}

	return "mkfile -> file " + name + " created successfully", nil
}

func try_MkfileCommand(mkfile *mkfileCommand) (string, error) {
	if mkfile.r {
		// verificar si el directorio padre existe
		parent, _, err := utils.GetParentPathAndDestination(mkfile.path)
		if err != nil {
			return "", err
		}

		inodeIndex, _, err := utils.GetInodeByPath(global.CurrentUser.DiskName, parent, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}

		// si no existe el directorio padre, crear los padres necesarios
		if inodeIndex == -1 {
			// dividir la ruta en partes
			parentFolders, _, err := utils.GetParentAndDestination(mkfile.path)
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

			_, err = CreateParentDirectories(parentFolders, "", &sb, diskPath, partition)
			
			if err != nil {
				return "", err
			}

			// generar contenido de archivo simulado
			content := fillContent(mkfile.size)

			// dividir el contenido en bloques de 64 bytes
			chuncks := utils.GetContentChunks(content)

			// Crear el directorio
			newFile, err := createFile(mkfile.path, &sb, diskPath, partition, chuncks)
			if err != nil {
				return "", err
			}

			return newFile, nil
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

		inodeIndex, _, err = utils.GetInodeByPath(global.CurrentUser.DiskName, mkfile.path, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}
		if inodeIndex != -1 {
			return "", errors.New("file already exists: " + mkfile.path)
		}

		// generar contenido de archivo simulado
		content := fillContent(mkfile.size)

		// dividir el contenido en bloques de 64 bytes
		chuncks := utils.GetContentChunks(content)

		// Crear el directorio
		newFile, err := createFile(mkfile.path, &sb, diskPath, partition, chuncks)
		if err != nil {
			return "", err
		}
		return newFile, nil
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

		inodeIndex, _, err := utils.GetInodeByPath(global.CurrentUser.DiskName, mkfile.path, global.CurrentUser.PartitionId)
		if err != nil {
			return "", err
		}
		if inodeIndex != -1 {
			return "", errors.New("file already exists: " + mkfile.path)
		}

		// generar contenido de archivo simulado
		content := fillContent(mkfile.size)

		// dividir el contenido en bloques de 64 bytes
		chuncks := utils.GetContentChunks(content)

		// Crear el directorio
		newFile, err := createFile(mkfile.path, &sb, diskPath, partition, chuncks)
		if err != nil {
			return "", err
		}
		return newFile, nil
	}
}

func createFile(filePath string, sb *structures.SuperBlock, partitionPath string, mountedPartition *structures.Partition, chunks []string) (string, error) {
	parentDir, destFile, err := utils.GetParentPathAndDestination(filePath)
	if err != nil {
		return "", err
	}

	if len(destFile) > 12 {
		return "", errors.New("file name exceeds 12 characters")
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
			copy(newFolderBlock.B_content[0].B_name[:], []byte(destFile))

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
				I_block: [15]int32{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
				I_type:  [1]byte{'1'}, // tipo archivo
				I_perm:  [3]byte{'6', '6', '4'},
			}

			// Crear el bloques del archivo
			for i := 0; i < len(chunks); i++ {
				// Actualizamos el inodo del archivo
				newInode.I_block[i] = sb.S_blocks_count

				// Creamos el bloque del archivo
				fileBlock := &structures.Fileblock{
					B_content: [64]byte{},
				}
				// Copiamos el texto de usuarios en el bloque
				copy(fileBlock.B_content[:], chunks[i])

				// Serializar el bloque de users.txt
				err = fileBlock.WriteToFile(partitionPath, int64(sb.S_first_blo))
				if err != nil {
					return "", err
				}

				// Actualizar el bitmap de bloques
				err = sb.IncreaseBlock(partitionPath)
				if err != nil {
					return "", err
				}

				// Actualizamos el superbloque
				sb.S_blocks_count++
				sb.S_free_blocks_count--
				sb.S_first_blo += sb.S_block_s
			}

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

			// Serializar el superbloque
			err = sb.WriteToFile(partitionPath, int64(mountedPartition.Part_start))
			if err != nil {
				return "", fmt.Errorf("error writing superblock to file: %w", err)
			}
			return filePath, nil
		}

		if i >= 12 {
			return "", errors.New("no enough space to create new file")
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
				
				content.B_inodo = sb.S_inodes_count
				copy(content.B_name[:], []byte(destFile))

				folderBlock.B_content[indexContent] = content

				folderBlock.WriteToFile(partitionPath, int64(sb.S_block_start+sb.S_block_s*blockIndex))

				newInode := &structures.Inode{
					I_uid:   global.CurrentUser.Uid,
					I_gid:   global.CurrentUser.Gid,
					I_s:     0,
					I_atime: float32(time.Now().Unix()),
					I_ctime: float32(time.Now().Unix()),
					I_mtime: float32(time.Now().Unix()),
					I_block: [15]int32{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
					I_type:  [1]byte{'1'}, // tipo archivo
					I_perm:  [3]byte{'6', '6', '4'},
				}

				// Crear el bloques del archivo
				for i := 0; i < len(chunks); i++ {
					// Actualizamos el inodo del archivo
					newInode.I_block[i] = sb.S_blocks_count

					// Creamos el bloque del archivo
					fileBlock := &structures.Fileblock{
						B_content: [64]byte{},
					}
					// Copiamos el texto de usuarios en el bloque
					copy(fileBlock.B_content[:], chunks[i])

					// Serializar el bloque de users.txt
					err = fileBlock.WriteToFile(partitionPath, int64(sb.S_first_blo))
					if err != nil {
						return "", err
					}

					// Actualizar el bitmap de bloques
					err = sb.IncreaseBlock(partitionPath)
					if err != nil {
						return "", err
					}

					// Actualizamos el superbloque
					sb.S_blocks_count++
					sb.S_free_blocks_count--
					sb.S_first_blo += sb.S_block_s
				}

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

				// Serializar el superbloque
				err = sb.WriteToFile(partitionPath, int64(mountedPartition.Part_start))
				if err != nil {
					return "", fmt.Errorf("error writing superblock to file: %w", err)
				}
				return filePath, nil
			}
		}
	}
	return "", errors.New("no enough space to create new file")
}

func fillContent(size int) string {
	content := ""
	for len(content) < size {
		content += "0123456789"
	}
	return content[:size] // Recorta la cadena al tamaño exacto
}