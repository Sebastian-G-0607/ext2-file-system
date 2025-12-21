package commands

import (
	structures "Backend/structures"
	utils "Backend/utils"
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type FdiskCommand struct {
	size     int
	unit     string
	diskName string
	typeP    string
	fit      string
	name     string
}

func ParseFdiskCommand(parts []string) (string, error) {
	commandParams := &FdiskCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-size=[+-]?\d+|-unit=[kKmMBb]|-fit=[bBfFwW]{2}|-diskname="[^"]+"|-diskname=[^\s]+|-type=[PEL]|-name="[^"]+"|-name=[^\s]+`)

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
		if len(kv) != 2 {
			return "", fmt.Errorf("invalid parameter format: %s", match)
		}
		param, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch param {
		case "-size":
			size, err := strconv.Atoi(value)
			if err != nil || size <= 0 {
				return "", errors.New("size must be a positive integer")
			}
			commandParams.size = size

		case "-unit":
			if value != "K" && value != "M" && value != "B" && value != "k" && value != "m" && value != "b" {
				return "", errors.New("unit must be K, M, or B")
			}
			commandParams.unit = strings.ToUpper(value)

		case "-diskname":
			if !strings.HasSuffix(value, ".mia") {
				return "", errors.New("diskname must have .mia extension")
			}
			commandParams.diskName = value

		case "-type":
			if value != "P" && value != "E" && value != "L" {
				return "", errors.New("type must be P, E, or L")
			}
			commandParams.typeP = strings.ToUpper(value)

		case "-fit":
			value = strings.ToUpper(value)
			if value != "BF" && value != "FF" && value != "WF" {
				return "", errors.New("fit must be BF, FF, or WF")
			}
			commandParams.fit = value

		case "-name":
			commandParams.name = value
		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	if commandParams.size == 0 {
		return "", errors.New("missing required parameter: -size")
	}

	if commandParams.unit == "" {
		commandParams.unit = "K"
	}

	if commandParams.diskName == "" {
		return "", errors.New("missing required parameter: -diskname")
	}

	if commandParams.typeP == "" {
		commandParams.typeP = "P"
	}

	if commandParams.fit == "" {
		commandParams.fit = "WF"
	}

	if commandParams.name == "" {
		return "", errors.New("missing required parameter: -name")
	}

	partitionCreated, err := try_fdiskCommand(commandParams)
	if err != nil {
		return "", err
	}

	return partitionCreated, nil
}

func try_fdiskCommand(fdisk *FdiskCommand) (string, error) {
	// convertir tamaño a bytes
	sizeInBytes, err := utils.ToBytes(fdisk.size, fdisk.unit)
	if err != nil {
		fmt.Println("error converting size:", err)
		return "", err
	}

	if fdisk.typeP == "P" {
		partitionCreated, err := createPrimaryPartition(fdisk, sizeInBytes)
		if err != nil {
			fmt.Println("error while creating primary partition:", err)
			return "", err
		}
		return partitionCreated, nil

	} else if fdisk.typeP == "E" {
		partitionCreated, err := createExtendedPartition(fdisk, sizeInBytes)
		if err != nil {
			fmt.Println("error while creating extended partition:", err)
			return "", err
		}
		return partitionCreated, nil

	} else if fdisk.typeP == "L" {
		partitionCreated, err := createLogicalPartition(fdisk, sizeInBytes)
		if err != nil {
			fmt.Println("error while creating logical partition:", err)
			return "", err
		}
		return partitionCreated, nil
	}

	return "", nil
}

func createPrimaryPartition(fdisk *FdiskCommand, sizeBytes int) (string, error) {
	// Crear una instancia de MBR
	var mbr_disk structures.MBR

	// Deserializar la estructura MBR desde un archivo binario
	err := mbr_disk.ReadFromFile(fdisk.diskName)
	if err != nil {
		fmt.Println("error reading MBR from "+fdisk.diskName, err)
		return "", err
	}

	if PartitionExists(&mbr_disk, fdisk.name) {
		return "", errors.New("a partition with the same name already exists")
	}

	// obtener la primera partición disponible
	availablePartition, partitionStart, index := mbr_disk.GetFirstFreePartition()
	if availablePartition == nil {
		return "", errors.New("there are already 4 partitions created")
	}

	// verificar si hay espacio suficiente
	if !mbr_disk.HasEnoughSpace(index, partitionStart, sizeBytes) {
		return "", errors.New("not enough space to create the partition")
	}

	// crear la partición con los parámetros proporcionados
	availablePartition.CreatePartition(fdisk.typeP, fdisk.fit, partitionStart, sizeBytes, fdisk.name)

	// colocar la partición en el MBR
	mbr_disk.Mbr_partitions[index] = *availablePartition

	// serializar el MBR en el archivo binario
	err = mbr_disk.WriteToFile(fdisk.diskName)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\nnew primary partition crated in " + fdisk.diskName + "\n")
	// mbr_disk.Print()
	mbr_disk.PrintDetailed(fdisk.diskName)

	return "fdisk -> primary partition created: " + fdisk.name + " in " + fdisk.diskName, nil
}

func createExtendedPartition(fdisk *FdiskCommand, sizeBytes int) (string, error) {
	// Crear una instancia de MBR
	var mbr_disk structures.MBR

	// Deserializar la estructura MBR desde un archivo binario
	err := mbr_disk.ReadFromFile(fdisk.diskName)
	if err != nil {
		fmt.Println("error reading MBR from "+fdisk.diskName, err)
		return "", err
	}

	if PartitionExists(&mbr_disk, fdisk.name) {
		return "", errors.New("a partition with the same name already exists")
	}

	// verificar si ya existe una partición extendida
	if mbr_disk.HasExtendedPartition() {
		return "", errors.New("there is already an extended partition")
	}

	// obtener la primera partición disponible
	availablePartition, partitionStart, index := mbr_disk.GetFirstFreePartition()
	if availablePartition == nil {
		return "", errors.New("there are already 4 partitions created")
	}

	// verificar si hay espacio suficiente
	if !mbr_disk.HasEnoughSpace(index, partitionStart, sizeBytes) {
		return "", errors.New("not enough space to create the partition")
	}

	// crear la partición con los parámetros proporcionados
	availablePartition.CreatePartition(fdisk.typeP, fdisk.fit, partitionStart, sizeBytes, fdisk.name)

	// crear el EBR y escribirlo en el archivo al inicio de la partición extendida
	err = createEBR(fdisk, partitionStart)

	if err != nil {
		fmt.Println("error creating EBR for extended partition:", err)
		return "", err
	}

	// colocar la partición en el MBR
	mbr_disk.Mbr_partitions[index] = *availablePartition

	// serializar el MBR en el archivo binario
	err = mbr_disk.WriteToFile(fdisk.diskName)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\nnew extended partition crated in " + fdisk.diskName + "\n")
	// mbr_disk.Print()
	mbr_disk.PrintDetailed(fdisk.diskName)

	return "fdisk -> extended partition created: " + fdisk.name + " in " + fdisk.diskName, nil
}

func createEBR(fdisk *FdiskCommand, start int) error {
	ebr := &structures.EBR{
		Ebr_part_mount: [1]byte{'0'}, //status inactive
		Ebr_part_fit:   [1]byte{fdisk.fit[0]},
		Ebr_part_start: int32(start) + int32(binary.Size(structures.EBR{})),
		Ebr_part_s:     -1, // size of logical
		Ebr_part_next:  -1,
		Ebr_part_name:  [16]byte{'0'},
	}

	err := ebr.WriteToFile(fdisk.diskName, start)
	if err != nil {
		fmt.Println("error creating EBR:", err)
		return err
	}

	fmt.Println("\nEBR successfully created in: " + fdisk.diskName + "\n")
	ebr.Print()

	ebr.ReadFromFile(fdisk.diskName, int32(start))

	return nil
}

func createLogicalPartition(fdisk *FdiskCommand, sizeBytes int) (string, error) {
	var mbr_disk structures.MBR

	err := mbr_disk.ReadFromFile(fdisk.diskName)
	if err != nil {
		fmt.Println("error reading MBR from "+fdisk.diskName, err)
		return "", err
	}

	for _, part := range mbr_disk.Mbr_partitions {
		if part.Part_type[0] == 'E' {
			logical, err := CreateLogical(&part, sizeBytes, fdisk)

			if err != nil {
				return "", err
			}
			return "fdisk -> logical partition created: " + logical + " in " + fdisk.diskName, nil
		}
	}

	return "", errors.New("no extended partition found to create logical partition")
}

func CreateLogical(partition *structures.Partition, sizeBytes int, fdisk *FdiskCommand) (string, error) {
	// lógica para crear partición lógica de manera recursiva
	ebr := &structures.EBR{}
	err := ebr.ReadFromFile(fdisk.diskName, partition.Part_start)
	if err != nil {
		fmt.Println("error reading EBR from "+fdisk.diskName, err)
		return "", err
	}

	exists, err := LogicalPartitionExists(ebr, fdisk.name, fdisk.diskName)
	if err != nil {
		return "", err
	}
	if exists {
		return "", errors.New("a logical partition with the same name already exists")
	}

	var offset int32 = partition.Part_start

	for ebr.Ebr_part_next != -1 {
		offset = ebr.Ebr_part_next
		nextEBR := &structures.EBR{}
		err := nextEBR.ReadFromFile(fdisk.diskName, ebr.Ebr_part_next)
		if err != nil {
			fmt.Println("error reading next EBR from "+fdisk.diskName, err)
			return "", err
		}
		ebr = nextEBR
	}

	// validar si tamaño particion lógica + ebr cabe en la extendida
	totalLogicalSize := sizeBytes + binary.Size(structures.EBR{})
	endOfExtended := partition.Part_start + partition.Part_s

	if (ebr.Ebr_part_start + int32(totalLogicalSize)) > endOfExtended {
		return "", errors.New("not enough space to create the logical partition")
	}

	// actualizar el ebr anterior
	ebr.Ebr_part_s = int32(sizeBytes)
	copy(ebr.Ebr_part_name[:], fdisk.name)
	ebr.Ebr_part_next = ebr.Ebr_part_start + int32(sizeBytes)

	err = ebr.WriteToFile(fdisk.diskName, int(offset))

	// crear nueva partición lógica
	err = createEBR(fdisk, int(ebr.Ebr_part_next))
	if err != nil {
		fmt.Println("error creating logical EBR:", err)
		return "", err
	}

	return fdisk.name, nil
}

func PartitionExists(mbr *structures.MBR, name string) bool {
	for _, partition := range mbr.Mbr_partitions {
		partName := strings.Trim(string(partition.Part_name[:]), "\x00 ")
		if partName == name {
			return true
		}
	}
	return false
}

func LogicalPartitionExists(ebr *structures.EBR, name string, diskName string) (bool, error) {
	for ebr.Ebr_part_next != -1 {
		// limpiar bytes nulos y espacios antes de comparar
		if strings.Trim(string(ebr.Ebr_part_name[:]), "\x00 ") == name {
			return true, nil
		}
		nextEBR := &structures.EBR{}
		err := nextEBR.ReadFromFile(diskName, ebr.Ebr_part_next)
		if err != nil {
			fmt.Println("error reading next EBR from "+diskName, err)
			return false, err
		}
		ebr = nextEBR
	}
	return false, nil
}
