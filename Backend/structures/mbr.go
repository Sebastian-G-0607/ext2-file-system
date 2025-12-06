package structures

import (
	"encoding/binary"
	"os"
)

type MBR struct {
	Mbr_tamano 			int32
	Mbr_fecha_creacion 	float32
	Mbr_dsk_signature 	int32
	Mbr_dsk_fit 		[1]byte
	Mbr_partitions 		[4]Partition
}

func (mbr *MBR) WriteToFile(diskName string) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	var path string = wd + "/disks/" + diskName
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Serializar la estructura MBR directamente en el archivo
	err = binary.Write(file, binary.LittleEndian, mbr)
	if err != nil {
		return err
	}

	return nil
}