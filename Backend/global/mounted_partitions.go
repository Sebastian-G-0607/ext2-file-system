package global

import (
	"Backend/structures"
	utils "Backend/utils"
	"errors"
)

// 202300694   --  94 decimal = 5E hexadecimal
const LastDigitsHex string = "5E"

var (
	// MountedPartitions[id] = path -> hash map
	MountedPartitions map[string]string = make(map[string]string) // save path of partitions
)

func RemovePartition(id string) error {
	_, exists := MountedPartitions[id]
	if !exists {
		return errors.New("partition not found in mounted partitions")
	}

	delete(MountedPartitions, id)
	return nil
}

func GetMountedPartition(id string) (*structures.Partition, string, error) {
	path := MountedPartitions[id]
	if path == "" {
		return nil, "", errors.New("partition not mounted")
	}

	var mbr structures.MBR

	err := mbr.ReadFromFile(path)
	if err != nil {
		return nil, "", err
	}

	// buscar la partición con el id especificado
	partition, err := mbr.GetPartitionByID(id)
	if partition == nil {
		return nil, "", err
	}

	return partition, path, nil
}

// obtener todas las particiones montadas desde los archivos .mia de /disks
func GetAllMountedPartitionsFromFiles() error {
	// obtiene los paths de los discos
	disks, err := utils.GetAllDisksInDirectory()
	if err != nil {
		return err
	}

	for _, diskPath := range disks {
		// crear una instancia de MBR
		var mbr structures.MBR

		// deserializar la estructura MBR desde un archivo binario
		err := mbr.ReadFromFile(diskPath)
		if err != nil {
			return err
		}

		// Recorrer las particiones del MBR y agregar las montadas al mapa
		for i := 0; i < 4; i++ {
			partition := mbr.Mbr_partitions[i]
			if partition.Part_status[0] == '1' && partition.Part_id[0] != '0' {
				id := string(partition.Part_id[:])
				MountedPartitions[id] = diskPath
			}
		}
	}
	return nil
}

func GetMountedPartitionSuperblock(idPartition string) (*structures.SuperBlock, *structures.Partition, string, error) {
	path := MountedPartitions[idPartition]
	if path == "" {
		return nil, nil, "", errors.New("la partición no está montada")
	}
	
	absPath, err := utils.GetPathOfDisk(path)
	if err != nil {
		return nil, nil, "", err
	}

	var mbr structures.MBR

	err = mbr.ReadFromFile(path)
	if err != nil {
		return nil, nil, "", err
	}

	partition, err := mbr.GetPartitionByID(idPartition)
	if partition == nil {
		return nil, nil, "", err
	}

	var sb structures.SuperBlock

	err = sb.ReadFromFile(absPath, int64(partition.Part_start))
	if err != nil {
		return nil, nil, "", err
	}

	return &sb, partition, path, nil
}

func GetMountedPartitionForReports(id string) (*structures.MBR, *structures.SuperBlock, string, error) {
	path := MountedPartitions[id]
	if path == "" {
		return nil, nil, "", errors.New("partition not mounted")
	}

	var mbr structures.MBR
	
	absPath, err := utils.GetPathOfDisk(path)
	if err != nil {
		return nil, nil, "", err
	}

	err = mbr.ReadFromFile(path)
	if err != nil {
		return nil, nil, "", err
	}

	partition, err := mbr.GetPartitionByID(id)
	if partition == nil {
		return nil, nil, "", err
	}

	var sb structures.SuperBlock

	err = sb.ReadFromFile(absPath, int64(partition.Part_start))
	if err != nil {
		return nil, nil, "", err
	}

	return &mbr, &sb, path, nil
}