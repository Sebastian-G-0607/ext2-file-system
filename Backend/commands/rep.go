package commands

import (
	global "Backend/global"
	reports "Backend/reports"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type RepCommand struct {
	name 		string
	nameReport 	string
	id  		string
}

func ParseRepCommand(parts []string) (string, error) {
	commandParams := &RepCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-name="[^"]+"|-name=[^\s]+"|-namereport="[^"]+"|-namereport=[^\s]+"|-id="[^"]+"|-id=[^\s]+"`)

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
		case "-name":
			if value == "" {
				return "", errors.New("name cannot be empty")
			}
			commandParams.name = value

		case "-namereport":
			if value == "" {
				return "", errors.New("namereport cannot be empty")
			}
			commandParams.nameReport = value

		case "-id":
			if value == "" {
				return "", errors.New("id cannot be empty")
			}
			commandParams.id = value

		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	if commandParams.name == "" {
		return "", errors.New("missing required parameter: -name")
	}
	
	if commandParams.nameReport == "" {
		return "", errors.New("missing required parameter: -namereport")
	}
	
	if commandParams.id == "" {
		return "", errors.New("missing required parameter: -id")
	}

	res, err := try_RepCommand(commandParams)
	if err != nil {
		return "", err
	}

	return "rep -> report created " + res, nil
}

func try_RepCommand(rep *RepCommand) (string, error) {
	mountedMbr, mountedSb, diskName, err := global.GetMountedPartitionForReports(rep.id)
	if err != nil {
		return "", err
	}

	var file string
	switch rep.name {
		case "mbr":
			file, err = reports.ReportMBR(mountedMbr, rep.nameReport, diskName)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "disk":
			file, err = reports.ReportDisk(mountedMbr, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "inode":
			file, err = reports.ReportInode(mountedMbr, mountedSb, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "block":
			file, err = reports.ReportBlock(mountedSb, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "bm_bloc":
			file, err = reports.ReportBlocksBM(mountedSb, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "bm_inode":
			file, err = reports.ReportInodesBM(mountedSb, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "tree":
			file, err = reports.ReportTree(mountedMbr, mountedSb, diskName, rep.nameReport)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		case "sb":
			file, err = reports.ReportSB(mountedSb, rep.nameReport, diskName)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		default:
			return "", fmt.Errorf("unknown report name: %s", rep.name)
	}

	return file, err
}

