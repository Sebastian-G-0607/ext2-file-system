package commands

import (
	global "Backend/global"
	structures "Backend/structures"
	"Backend/utils"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type MkfsCommand struct {
	id    string
	typeP string
}

func ParseMkfsCommand(tokens []string) (string, error) {
	commandParams := &MkfsCommand{}

	args := strings.Join(tokens, " ")
	re := regexp.MustCompile(`(?i)-id=[^\s]+|-type=[^\s]+`)
	matches := re.FindAllString(args, -1)

	if len(matches) != len(tokens) {
		for _, token := range tokens {
			if !re.MatchString(token) {
				return "", fmt.Errorf("parámetro inválido: %s", token)
			}
		}
	}

	for _, match := range matches {
		kv := strings.SplitN(match, "=", 2)
		if len(kv) != 2 {
			return "", fmt.Errorf("formato de parámetro inválido: %s", match)
		}
		key, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch key {
		case "-id":
			if value == "" {
				return "", errors.New("id parameter is required")
			}
			commandParams.id = value
		case "-type":
			if value != "full" {
				return "", errors.New("type parameter must be 'full'")
			}
			commandParams.typeP = value
		default:
			return "", fmt.Errorf("unrecognized parameter: %s", key)
		}
	}

	if commandParams.id == "" {
		return "", errors.New("missing required parameter: -id")
	}

	if commandParams.typeP == "" {
		commandParams.typeP = "full"
	}

	err := formatDisk(commandParams)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("mkfs -> partition %s successfully formatted  with system %s", commandParams.id, "EXT2"), nil
}

func formatDisk(mkfs *MkfsCommand) error {
	mountedPartition, partitionPath, err := global.GetMountedPartition(mkfs.id)
	if err != nil {
		return err
	}

	// calcular el valor de n. n = cantidad de inodos, 3n = cantidad de bloques
	n := calculateNumberOfInodes(mountedPartition)

	// crear nuevo superbloque
	superBlock := createSuperBlock(mountedPartition, n)

	// crear bitmaps
	err = superBlock.CreateBitMaps(partitionPath)
	if err != nil {
		return err
	}

	path, err := utils.GetPathOfDisk(partitionPath)
	if err != nil {
		return err
	}
	
	// crear archivo de usuarios
	err = superBlock.CreateUsersFile(path)
	if err != nil {
		return err
	}

	err = superBlock.WriteToFile(path, int64(mountedPartition.Part_start))
	if err != nil {
		return err
	}

	superBlock.Print()

	return nil
}

func calculateNumberOfInodes(partition *structures.Partition) int32 {
	// numerador: tamaño de la partición menos el tamaño del superblock
	numerator := int(partition.Part_s) - binary.Size(structures.SuperBlock{})

	// denominador base: 4 + tamaño de inodos + 3 * tamaño de bloques de archivo
	baseDenominator := 4 + binary.Size(structures.Inode{}) + 3*binary.Size(structures.Fileblock{})

	// calcular n
	n := math.Floor(float64(numerator) / float64(baseDenominator))

	return int32(n)
}

func createSuperBlock(partition *structures.Partition, n int32) *structures.SuperBlock {
	// calcular punteros de las estructuras
	bitmap_inode_start, bitmap_block_start, inode_start, block_start := calculateStartPositions(partition, n)

	superBlock := &structures.SuperBlock{
		S_filesystem_type:   2,
		S_inodes_count:      0,
		S_blocks_count:      0,
		S_free_inodes_count: int32(n),
		S_free_blocks_count: int32(n * 3),
		S_mtime:             float32(time.Now().Unix()),
		S_umtime:            float32(time.Now().Unix()),
		S_mnt_count:         1,
		S_magic:             0xEF53,
		S_inode_s:           int32(binary.Size(structures.Inode{})),
		S_block_s:           int32(binary.Size(structures.Fileblock{})),
		S_first_ino:         inode_start,
		S_first_blo:         block_start,
		S_bm_inode_start:    bitmap_inode_start,
		S_bm_block_start:    bitmap_block_start,
		S_inode_start:       inode_start,
		S_block_start:       block_start,
	}
	return superBlock
}

func calculateStartPositions(partition *structures.Partition, n int32) (int32, int32, int32, int32) {
	superblockSize := int32(binary.Size(structures.SuperBlock{}))
	inodeSize := int32(binary.Size(structures.Inode{}))

	bmInodeStart := partition.Part_start + superblockSize
	bmBlockStart := bmInodeStart + n
	inodeStart := bmBlockStart + (3 * n)
	blockStart := inodeStart + (inodeSize * n)

	return bmInodeStart, bmBlockStart, inodeStart, blockStart
}
