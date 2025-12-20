package reports

import (
	structures "Backend/structures"
	utils "Backend/utils"
	"fmt"
	"os"
	"strings"
)

func ReportBlocksBM(superblock *structures.SuperBlock, diskName string, path string) (string, error) {
	absPath, err := utils.GetPathOfDisk(diskName)

	if err != nil {
		return "", fmt.Errorf("error getting absolute path of disk: %v", err)
	}

	file, err := os.Open(absPath)
	if err != nil {
		return "", fmt.Errorf("error opening disk file: %v", err)
	}
	defer file.Close()

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	pathOfFFile := wd + "/graphviz/blocks_bitmap/" + path + ".txt"

	// calcular el número total de bloques
	totalBlocks := superblock.S_blocks_count + superblock.S_free_blocks_count

	// obtener el contenido del bitmap de bloques
	var bitmapContent strings.Builder

	for i := int32(0); i < totalBlocks; i++ {
		// establecer el puntero
		_, err := file.Seek(int64(superblock.S_bm_block_start+i), 0)
		if err != nil {
			return "", fmt.Errorf("error setting pointer in file: %v", err)
		}

		char := make([]byte, 1)
		_, err = file.Read(char)
		if err != nil {
			return "", fmt.Errorf("error reading byte from file: %v", err)
		}

		// agregar el carácter
		bitmapContent.WriteByte(char[0])

		if (i+1)%20 == 0 {
			bitmapContent.WriteString("\n")
		}
	}

	txtFile, err := os.Create(pathOfFFile)
	if err != nil {
		return "", fmt.Errorf("error creating txt file: %v", err)
	}
	defer txtFile.Close()

	_, err = txtFile.WriteString(bitmapContent.String())
	if err != nil {
		return "", fmt.Errorf("error writing to txt file: %v", err)
	}

	return pathOfFFile, nil
}
