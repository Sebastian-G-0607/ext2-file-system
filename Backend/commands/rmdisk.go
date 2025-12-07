package commands

import (
	"Backend/utils"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type RmdiskCommand struct {
	diskName string
}

func ParseRmdiskCommand(parts []string) (string, error) {
	commandParams := &RmdiskCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-diskname="[^"]+"`)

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
			commandParams.diskName = value
		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	if commandParams.diskName == "" {
		return "", fmt.Errorf("diskname parameter is required")
	}

	removed, err := RemoveDisk(commandParams.diskName)

	return fmt.Sprintf("rmdisk -> disk was removed successfully: %s", removed), err
}

func RemoveDisk(diskName string) (string, error) {
	// obtener la ruta del disco
	diskPath, err := utils.GetPathOfDisk(diskName)
	if err != nil {
		return "", err
	}

	// eliminar el archivo del disco
	err = os.Remove(diskPath)
	if err != nil {
		return "", err
	}

	return diskName, nil
}
