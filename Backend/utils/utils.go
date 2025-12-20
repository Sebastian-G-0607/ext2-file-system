package utils

import (
	structures "Backend/structures"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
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

func GetInodeByPath(diskName string, filePath string, idPartition string) (int, structures.Inode, error) {
	diskFilePath, err := GetPathOfDisk(diskName)
	if err != nil {
		return -1, structures.Inode{}, err
	}

	// si el path es /, retornar el inodo raíz
	if filePath == "/" {
		var mbr structures.MBR
		err = mbr.ReadFromFile(diskName)
		if err != nil {
			return -1, structures.Inode{}, err
		}
		
		partition, err := mbr.GetPartitionByID(idPartition)
		if err != nil {
			return -1, structures.Inode{}, err
		}
		
		var superblock structures.SuperBlock
		err = superblock.ReadFromFile(diskFilePath, int64(partition.Part_start))
		if err != nil {
			return -1, structures.Inode{}, err
		}
		
		var rootInode structures.Inode
		err = rootInode.ReadFromFile(diskFilePath, int64(superblock.S_inode_start))
		if err != nil {
			return -1, structures.Inode{}, err
		}
		
		return 0, rootInode, nil
	}

	// obtiene el mbr
	var mbr structures.MBR
	err = mbr.ReadFromFile(diskName)
	if err != nil {
		return -1, structures.Inode{}, err
	}

	partition, err := mbr.GetPartitionByID(idPartition)
	if err != nil {
		return -1, structures.Inode{}, err
	}

	// obtener el superbloque
	var superblock structures.SuperBlock
	err = superblock.ReadFromFile(diskFilePath, int64(partition.Part_start))
	if err != nil {
		return -1, structures.Inode{}, err
	}

	// la ruta debe ser absoluta (empezar con '/')
	if !strings.HasPrefix(filePath, "/") {
		return -1, structures.Inode{}, errors.New("path must start with '/'")
	}

	// divide la ruta en partes (sin elementos vacíos)
	parts := strings.FieldsFunc(filePath, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return -1, structures.Inode{}, errors.New("invalid path")
	}
	// busca recursivamente mandando la lista de partes
	inodeIndex, inode, err := GetInodeStructure(diskFilePath, superblock, parts, int64(superblock.S_inode_start), 0)
	if err != nil {
		return -1, structures.Inode{}, err
	}
	inode.Print()

	if inodeIndex == -1 {
		return -1, structures.Inode{}, nil
	}

	return inodeIndex, inode, nil
}

func GetInodeStructure(diskFilePath string, sb structures.SuperBlock, parts []string, offset int64, indexInode int) (int, structures.Inode, error) {
	// obtener el inodo en el offset dado
	var inode structures.Inode
	err := inode.ReadFromFile(diskFilePath, offset)

	// caso base: si el inodo es de tipo archivo y parts solo tiene un elemento, retornar el índice del inodo
	if len(parts) == 0 {
		return indexInode, inode, nil
	}

	if err != nil {
		fmt.Println("error reading inode:", err)
		return -1, structures.Inode{}, err
	}

	// para cada bloque del inodo, busco recursivamente
	for i, block := range inode.I_block {
		// bloques indirectos no manejados
		if i == 12 || i == 13 || i == 14 {
			return -1, structures.Inode{}, nil
		}

		if block == -1 {
			continue
		}

		if len(parts) >= 1 && inode.I_type[0] == '1' {
			// si es un archivo y quedan partes por buscar, no se puede continuar
			return -1, structures.Inode{}, nil
		}

		// obtener el bloque
		var folderBlock structures.Folderblock

		err := folderBlock.ReadFromFile(diskFilePath, int64(sb.S_block_start+sb.S_block_s*block))
		if err != nil {
			fmt.Println("error reading folder block:", err)
			return -1, structures.Inode{}, err
		}

		// recorrer solo los punteros de índice 2 y 3 (si existen)
		for i := 0; i <= 3 && i < len(folderBlock.B_content); i++ {
			folderPointer := folderBlock.B_content[i]
			if string(bytes.TrimRight(folderPointer.B_name[:], "\x00")) == parts[0] {
				// si coinciden, llamada recursiva con la siguiente parte
				return GetInodeStructure(diskFilePath, sb, parts[1:], int64(sb.S_inode_start+sb.S_inode_s*folderPointer.B_inodo), int(folderPointer.B_inodo))
			}
		}
	}
	// si no se encontró, retornar -1
	return -1, structures.Inode{}, nil
}

func ReadContentOfInode(diskFilePath string, sb structures.SuperBlock, inode structures.Inode, indexInode int) (string, error) {
	if inode.I_type[0] != '1' {
		return "", errors.New("inode is not a file")
	}
	var content strings.Builder
	// iterar sobre los bloques del inodo
	for i, block := range inode.I_block {
		if block == -1 {
			continue
		}
		// solo manejamos bloques directos (0-11)
		if i >= 12 {
			break
		}

		var fileBlock structures.Fileblock
		err := fileBlock.ReadFromFile(diskFilePath, int64(sb.S_block_start+sb.S_block_s*block))
		if err != nil {
			return "", err
		}

		content.Write(fileBlock.B_content[:])
	}

	inode.I_atime = float32(time.Now().Unix())

	// escribir el inodo actualizado
	err := inode.WriteToFile(diskFilePath, int64(sb.S_inode_start+sb.S_inode_s*int32(indexInode)))
	if err != nil {
		return "", err
	}

	return content.String(), nil
}

func GetParentDirectories(path string) ([]string, string) {
	path = filepath.Clean(path)

	components := strings.Split(path, string(filepath.Separator))

	var parentDirs []string

	for i := 1; i < len(components)-1; i++ {
		parentDirs = append(parentDirs, components[i])
	}

	destDir := components[len(components)-1]

	return parentDirs, destDir
}


func GetParentAndDestination(path string) ([]string, string, error) {
	// la ruta debe ser absoluta (empezar con '/')
	if !strings.HasPrefix(path, "/") {
		return nil, "", errors.New("path must start with '/'")
	}

	// divide la ruta en partes (sin elementos vacíos)
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return nil, "", errors.New("invalid path")
	}

	// obtener el nombre del archivo o carpeta (última parte)
	destination := parts[len(parts)-1]

	// obtener el directorio padre (todas las partes menos la última)
	parentDirectory := []string{}
	if len(parts) > 1 {
		parentDirectory = parts[:len(parts)-1]
	}

	return parentDirectory, destination, nil

}

func GetParentPathAndDestination(path string) (string, string, error) {
	// la ruta debe ser absoluta (empezar con '/')
	if !strings.HasPrefix(path, "/") {
		return "", "", errors.New("path must start with '/'")
	}

	// divide la ruta en partes (sin elementos vacíos)
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return "", "", errors.New("invalid path")
	}

	// obtener el nombre del archivo o carpeta (última parte)
	destination := parts[len(parts)-1]

	// obtener el directorio padre (todas las partes menos la última)
	if len(parts) == 1 {
		return "/", destination, nil // el padre es la raíz
	}

	parentParts := parts[:len(parts)-1]
	parentPath := "/" + strings.Join(parentParts, "/")

	return parentPath, destination, nil
}

func GetContentChunks(s string) []string {
	var blocks []string
	for i := 0; i < len(s); i += 64 {
		end := i + 64
		if end > len(s) {
			end = len(s)
		}
		blocks = append(blocks, s[i:end])
	}
	return blocks
}