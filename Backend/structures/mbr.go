package structures

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
)

type MBR struct {
	Mbr_tamano         int32
	Mbr_fecha_creacion float32
	Mbr_dsk_signature  int32
	Mbr_dsk_fit        [2]byte
	Mbr_partitions     [4]Partition
}

// métodos de MBR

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

func (mbr *MBR) ReadFromFile(diskPath string) error {
	// obtener la ruta del disco
	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	var path string = wd + "/disks/" + diskPath
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// tamaño del mbr en bytes
	mbrSize := binary.Size(mbr)
	if mbrSize <= 0 {
		return fmt.Errorf("invalid MBR size: %d", mbrSize)
	}

	// leer los primeros bytes del archivo que corresponden al tamaño del mbr
	buffer := make([]byte, mbrSize)
	_, err = file.Read(buffer)
	if err != nil {
		return err
	}

	// deserializar los bytes leídos
	reader := bytes.NewReader(buffer)
	err = binary.Read(reader, binary.LittleEndian, mbr)
	if err != nil {
		return err
	}

	return nil
}

func (mbr *MBR) HasEnoughSpace(i int, start int, size int) bool {
	for j := i; j < len(mbr.Mbr_partitions); j++ {
		if mbr.Mbr_partitions[j].Part_status[0] != byte('0') {
			startNextPartition := mbr.Mbr_partitions[j].Part_start
			if start+size <= int(startNextPartition) {
				return true
			}
		}
	}
	return (start + size) <= int(mbr.Mbr_tamano)
}

func (mbr *MBR) GetFirstFreePartition() (*Partition, int, int) {
	// Calcular el offset para el start de la partición
	offset := binary.Size(mbr) // Tamaño del MBR en bytes

	// recorrer las particiones del mbr
	for i := 0; i < len(mbr.Mbr_partitions); i++ {
		// si la partición está libre
		if mbr.Mbr_partitions[i].Part_status[0] == byte('0') && mbr.Mbr_partitions[i].Part_fit[0] == byte('0') && mbr.Mbr_partitions[i].Part_start == -1 {
			// devolver la partición, el offset y el índice
			return &mbr.Mbr_partitions[i], offset, i
		} else {
			// Calcular el nuevo offset para la siguiente partición, es decir, sumar el tamaño de la partición
			offset += int(mbr.Mbr_partitions[i].Part_s)
		}
	}
	return nil, -1, -1
}

func (mbr *MBR) HasExtendedPartition() bool {
	for _, partition := range mbr.Mbr_partitions {
		if partition.Part_type[0] == byte('E') {
			return true
		}
	}
	return false
}

// obtener partición por nombre
func (mbr *MBR) GetPartitionByName(name string) (*Partition, int) {
	for i, partition := range mbr.Mbr_partitions {
		partitionName := strings.Trim(string(partition.Part_name[:]), "\x00 ")
		inputName := strings.Trim(name, "\x00 ")
		if strings.EqualFold(partitionName, inputName) {
			return &partition, i
		}
	}
	fmt.Println("no partition found with name:", name)
	return nil, -1
}

// obtener partición por ID
func (mbr *MBR) GetPartitionByID(id string) (*Partition, error) {
	for i := 0; i < len(mbr.Mbr_partitions); i++ {
		// Convertir Part_name a string y eliminar los caracteres nulos
		partitionID := strings.Trim(string(mbr.Mbr_partitions[i].Part_id[:]), "\x00 ")
		// Convertir el id a string y eliminar los caracteres nulos
		inputID := strings.Trim(id, "\x00 ")
		// Si el nombre de la partición coincide, devolver la partición
		if strings.EqualFold(partitionID, inputID) {
			return &mbr.Mbr_partitions[i], nil
		}
	}
	return nil, errors.New("partición no encontrada")
}

func (mbr *MBR) PrintDetailed(diskName string) {
	output := mbr.ToStringDetailed(diskName)
	fmt.Print(output)
}

func (mbr *MBR) ToStringDetailed(diskName string) string {
	var sb strings.Builder
	sb.WriteString("=====================================\n")
	sb.WriteString(fmt.Sprintf("   Disk Name: %s\n", diskName))
	sb.WriteString(fmt.Sprintf("-> MBR Size: %d\n", mbr.Mbr_tamano))
	sb.WriteString(fmt.Sprintf("-> MBR Creation Date: %f\n", mbr.Mbr_fecha_creacion))
	sb.WriteString(fmt.Sprintf("-> MBR Disk Signature: %d\n", mbr.Mbr_dsk_signature))
	sb.WriteString(fmt.Sprintf("-> MBR Disk Fit: %s\n", string(mbr.Mbr_dsk_fit[:])))
	sb.WriteString("-> Partitions:\n")
	for _, partition := range mbr.Mbr_partitions {
		if partition.Part_type[0] == byte('E') {
			sb.WriteString(partition.ToString())
			ebrString, _ := getExtendedPartitionEBRsString(diskName, partition.Part_start)
			sb.WriteString(ebrString)
		} else {			
			sb.WriteString(partition.ToString())
			// obtener su superbloque si existe
			// if partition.Part_status[0] != byte('0') {
			// 	superBlock := &SuperBlock{}
			// 	err := superBlock.ReadFromFile(diskName, int64(partition.Part_start))
			// 	if err == nil {
			// 		sb.WriteString(superBlock.ToString())
			// 	}
			// }
		}
	}
	sb.WriteString("=====================================\n")
	return sb.String()
}

func (mbr *MBR) Print() {
	output := mbr.ToString()
	fmt.Print(output)
}

func (mbr *MBR) ToString() string {
	var sb strings.Builder
	sb.WriteString("=====================================\n")
	sb.WriteString(fmt.Sprintf("-> MBR Size: %d\n", mbr.Mbr_tamano))
	sb.WriteString(fmt.Sprintf("-> MBR Creation Date: %f\n", mbr.Mbr_fecha_creacion))
	sb.WriteString(fmt.Sprintf("-> MBR Disk Signature: %d\n", mbr.Mbr_dsk_signature))
	sb.WriteString(fmt.Sprintf("-> MBR Disk Fit: %s\n", string(mbr.Mbr_dsk_fit[:])))
	sb.WriteString("-> Partitions:\n")
	for _, partition := range mbr.Mbr_partitions {
		sb.WriteString(partition.ToString())
	}
	sb.WriteString("=====================================\n")
	return sb.String()
}

func printExtendedPartitionEBRs(diskName string, start int32) error {
	tempEBR := &EBR{}

	err := tempEBR.ReadFromFile(diskName, start)
	if err != nil {
		fmt.Println("error reading EBR from extended partition:", err)
		return err
	}

	if tempEBR.Ebr_part_next != -1 {
		tempEBR.Print()
		return printExtendedPartitionEBRs(diskName, tempEBR.Ebr_part_next)
	} else {
		tempEBR.Print()
		return nil
	}
}

func getExtendedPartitionEBRsString(diskName string, start int32) (string, error) {
	var sb strings.Builder
	tempEBR := &EBR{}

	err := tempEBR.ReadFromFile(diskName, start)
	if err != nil {
		return "", err
	}

	sb.WriteString(tempEBR.ToString())

	if tempEBR.Ebr_part_next != -1 {
		nextEBRs, err := getExtendedPartitionEBRsString(diskName, tempEBR.Ebr_part_next)
		if err != nil {
			return sb.String(), err
		}
		sb.WriteString(nextEBRs)
	}

	return sb.String(), nil
}
