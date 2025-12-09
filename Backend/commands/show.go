package commands

import (
	structures "Backend/structures"
	utils "Backend/utils"
)

func ParseShowCommand() (string, error) {
	// comando para mostrar el detalle de todos los discos en el sistema
	info, err := try_showCommand()
	if err != nil {
		return "", err
	}
	
	return "show -> stored disks:\n" + info, nil
}

func try_showCommand() (string, error) {
	// obtener los nombres de todos los discos en el sistema
	disks, err := utils.GetAllDisksInDirectory()
	if err != nil {
		return "", err
	}

	var info string

	for _, diskName := range disks {
		// Crear una instancia de MBR
		var mbr structures.MBR

		// Deserializar la estructura MBR desde un archivo binario
		err := mbr.ReadFromFile(diskName)
		if err != nil {
			return "", err
		}
		info += mbr.ToStringDetailed(diskName)
	}
	return info, nil
}