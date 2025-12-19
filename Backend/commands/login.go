package commands

import (
	global "Backend/global"
	structures "Backend/structures"
	utils "Backend/utils"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type LoginCommand struct {
	user string
	pass string
	id   string
}

func ParseLoginCommand(parts []string) (string, error) {
	commandParams := &LoginCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-user=[^\s]+|-user="[^"]+"|-pass=[^\s]+|-pass="[^"]+"|-id=[^\s]+|-id="[^"]+"`)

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
		case "-user":
			commandParams.user = value

		case "-pass":
			commandParams.pass = value

		case "-id":
			commandParams.id = value
		default:
			return "", fmt.Errorf("unknown parameter: %s", param)
		}
	}

	if commandParams.user == "" {
		return "", errors.New("missing required parameter: -user")
	}

	if commandParams.pass == "" {
		return "", errors.New("missing required parameter: -pass")
	}

	if commandParams.id == "" {
		return "", errors.New("missing required parameter: -id")
	}

	loggedinUser, err := try_loginUser(commandParams)
	if err != nil {
		return "", err
	}

	return "login -> user " + loggedinUser + " successfully logged in", nil
}

func try_loginUser(login *LoginCommand) (string, error) {
	// verificar que no haya un usuario ya logueado
	if global.CurrentUser.Username != "" {
		return "", errors.New("a user is already logged in")
	}
	// obtener el nombre del disco
	diskName, ok := global.MountedPartitions[login.id]

	if !ok || diskName == "" {
		return "", fmt.Errorf("partition %s is not mounted", login.id)
	}

	// leer el mbr del disco
	mbr := &structures.MBR{}
	err := mbr.ReadFromFile(diskName)
	if err != nil {
		return "", err
	}

	// obtener la partición con el id
	partition := &structures.Partition{}
	for _, part := range mbr.Mbr_partitions {
		id_part := strings.Trim(string(part.Part_id[:]), "\x00 ")
		inputId := strings.Trim(login.id, "\x00 ")
		if strings.EqualFold(id_part, inputId) {
			partition = &part
			break
		}
	}

	fmt.Println("\nlogin: partition found")
	partition.Print()
	// ruta absoluta del disco
	diskPath, err := utils.GetPathOfDisk(diskName)
	if err != nil {
		return "", err
	}

	// leer el superbloque
	superBlock := &structures.SuperBlock{}
	err = superBlock.ReadFromFile(diskPath, int64(partition.Part_start))
	if err != nil {
		return "", err
	}

	superBlock.Print()

	// leer el bloque de usuarios (bloque 2)
	contentBlock := &structures.Fileblock{}
	err = contentBlock.ReadFromFile(diskPath, int64(superBlock.S_block_start+superBlock.S_block_s)) // 2 es el bloque de usuarios

	if err != nil {
		return "", err
	}

	fmt.Println("\nlogin: users block found")
	contentBlock.Print()

	s := string(bytes.TrimRight(contentBlock.B_content[:], "\x00"))
	if s == "" {
		return "", errors.New("empty users block")
	}

	// buscar si hay un usuario con las credenciales dadas
	uid, username, gid, groupName, err := FindUser(login, s)
	if err != nil {
		return "", err
	}

	if uid == "" || username == "" || gid == "" || groupName == "" {
		return "", errors.New("invalid username or password")
	}

	uidInt, err := strconv.Atoi(uid)
	if err != nil {
		return "", err
	}

	gidInt, err := strconv.Atoi(gid)
	if err != nil {
		return "", err
	}

	global.CurrentUser.Uid = int32(uidInt)
	global.CurrentUser.Username = username
	global.CurrentUser.Gid = int32(gidInt)
	global.CurrentUser.GroupName = groupName
	global.CurrentUser.PartitionId = login.id
	global.CurrentUser.DiskName = diskName

	global.CurrentUser.Print()

	return global.CurrentUser.Username, nil
}

func FindUser(login *LoginCommand, content string) (string, string, string, string, error) {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}
		typ := strings.TrimSpace(parts[1])
		if typ != "U" {
			continue
		}

		// extraer valores: formato esperado: index,U,group,user,pass
		var uid, groupName, username, password string
		if len(parts) == 5 {
			uid = strings.TrimSpace(parts[0])
			groupName = strings.TrimSpace(parts[2])
			username = strings.TrimSpace(parts[3])
			password = strings.TrimSpace(parts[4])
		} else {
			continue
		}

		if login.user == username && login.pass == password {
			// obtener el gid del grupo
			gid, err := GetUserGroup(groupName, content)
			if err != nil {
				return "", "", "", "", err
			}
			return uid, username, gid, groupName, nil
		}
	}

	return "", "", "", "", fmt.Errorf("username or password incorrect")
}

func GetUserGroup(groupName string, content string) (string, error) {

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			continue
		}

		typ := strings.TrimSpace(parts[1])
		if typ != "G" {
			continue
		}

		groupID := strings.TrimSpace(parts[0])
		groupN := strings.TrimSpace(parts[2])

		if groupName == groupN {
			return groupID, nil
		}
	}

	return "", fmt.Errorf("group '%s' not found", groupName)
}
