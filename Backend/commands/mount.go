package commands

import (
	global "Backend/global"
	structures "Backend/structures"
	utils "Backend/utils"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type MountCommand struct {
	path string // nombre del disco
	name string // nombre para darle a la partición
}

func ParseMountCommand(parts []string) (string, error) {
	commandParams := &MountCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-diskname="[^"]+"|-diskname=[^\s]+|-name="[^"]+"|-name=[^\s]+`)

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
		case "-diskname":
			if value == "" {
				return "", errors.New("diskname cannot be empty")
			}
			commandParams.path = value
		case "-name":
			if value == "" {
				return "", errors.New("name cannot be empty")
			}
			commandParams.name = value
		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	// montar la partición en memoria
	mounted, err := MountPartition(commandParams)
	if err != nil {
		return "", err
	}

	return "mount -> partition mounted with id:" + mounted, nil
}

func MountPartition(mount *MountCommand) (string, error) {
	var mbr structures.MBR

	err := mbr.ReadFromFile(mount.path)
	if err != nil {
		fmt.Println("error reading MBR:", err)
		return "", err
	}

	// buscar partición por nombre
	partition, indexPartition := mbr.GetPartitionByName(mount.name)
	if partition == nil {
		fmt.Println("error: partition does not exist")
		return "", errors.New("partition does not exist")
	}

	// si el tipo de partición no es Primaria, error
	if partition.Part_type[0] != byte('P') {
		fmt.Println("error: only primary partitions can be mounted")
		return "", errors.New("only primary partitions can be mounted")
	}

	// generar id único para la partición
	idPartition, err := GenerateId(mount, indexPartition)
	if err != nil {
		fmt.Println("error generating partition id:", err)
		return "", err
	}

	path, ok := global.MountedPartitions[idPartition]
	if ok {
		return "", errors.New("partition already mounted: " + path) 
	}

	// guardar el path del disco de la partición montada en la lista de globales
	global.MountedPartitions[idPartition] = mount.path

	// actualizar estado de la partición
	partition.MountPartitionInMemory(indexPartition, idPartition)

	// guardar partición en MBR
	mbr.Mbr_partitions[indexPartition] = *partition

	// serializar MBR
	err = mbr.WriteToFile(mount.path)
	if err != nil {
		fmt.Println("error serializing MBR:", err)
		return "", err
	}

	return idPartition, nil
}

func GenerateId(mount *MountCommand, indexPartition int) (string, error) {
	// Asignar una letra a la partición
	letter, err := utils.GetLetterFromDisk(mount.path)
	if err != nil {
		fmt.Println("error getting letter from disk:", err)
		return "", err
	}

	// Crear id de partición
	idPartition := fmt.Sprintf("%s%d%s", global.LastDigitsHex, indexPartition+1, letter)

	return idPartition, nil
}
