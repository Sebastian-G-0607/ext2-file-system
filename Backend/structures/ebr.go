package structures

import (
	utils "Backend/utils"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

type EBR struct {
	Ebr_part_mount [1]byte		// partition status -> '0' unmounted, '1' mounted
	Ebr_part_fit   [1]byte		// partition fit -> BF | FF | WF
	Ebr_part_start int32		// start byte of logical partition
	Ebr_part_s     int32		// size of logical partition
	Ebr_part_next  int32		// next EBR byte offset
	Ebr_part_name  [16]byte		// partition name
}

func (ebr *EBR) WriteToFile(diskName string, start int) error {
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

	// posicionarse en el offset start (desde inicio)
	if start < 0 {
		return fmt.Errorf("invalid start offset: %d", start)
	}

	_, err = file.Seek(int64(start), 0)
	if err != nil {
		return err
	}

	// escribir la estructura EBR en esa posición
	err = binary.Write(file, binary.LittleEndian, ebr)
	if err != nil {
		return err
	}

	return nil
}

func (ebr *EBR) ReadFromFile(diskName string, start int32) error {
	// obtener la ruta del disco
	path, nil := utils.GetPathOfDisk(diskName)

	// leer el archivo binario
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("error opening disk file: %v", err)
	}
	defer file.Close()

	_, err = file.Seek(int64(start), 0)
	if err != nil {
		return err
	}

	// tamaño del ebr en bytes
	ebrSize := binary.Size(ebr)
	if ebrSize <= 0 {
		return fmt.Errorf("invalid MBR size: %d", ebrSize)
	}

	buffer := make([]byte, ebrSize)
	_, err = file.Read(buffer)
	if err != nil {
		return err
	}

	// deserializar la estructura
	reader := bytes.NewReader(buffer)
	err = binary.Read(reader, binary.LittleEndian, ebr)
	if err != nil {
		return err
	}

	return nil
}

func (ebr *EBR) Print() {
	fmt.Println("=====================================")
	fmt.Println("    -> EBR status:", string(ebr.Ebr_part_mount[:]))
	fmt.Println("    -> EBR fit:", string(ebr.Ebr_part_fit[:]))
	fmt.Println("    -> EBR start:", ebr.Ebr_part_start)
	fmt.Println("    -> EBR size:", ebr.Ebr_part_s)
	fmt.Println("    -> EBR next:", ebr.Ebr_part_next)
	fmt.Println("    -> EBR name:", string(ebr.Ebr_part_name[:]))
}
