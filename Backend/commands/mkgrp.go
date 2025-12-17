package commands

import (
	global "Backend/global"
	"Backend/utils"
	"errors"
	"fmt"
	"strconv"
	"regexp"
	"strings"
)

type MkgrpCommand struct {
	name  string
}

func ParseMkgrpCommand(tokens []string) (string, error) {
	commandParams := &MkgrpCommand{}

	args := strings.Join(tokens, " ")
	re := regexp.MustCompile(`(?i)-name="[^"]+"|-name=[^\s]+`)
	matches := re.FindAllString(args, -1)

	if len(matches) != len(tokens) {
		for _, token := range tokens {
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
		key, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		switch key {
			case "-name":
				if value == "" {
					return "", errors.New("name parameter is required")
				}
				commandParams.name = value
			default:
				return "", fmt.Errorf("unrecognized parameter: %s", key)
		}
	}

	if commandParams.name == "" {
		return "", errors.New("name parameter is required")
	}

	// verificar que el usuario logueado sea el root
	if global.CurrentUser.Username != "root" && global.CurrentUser.Uid != "1" {
		return "", errors.New("only the root user can create groups")
	}

	number, err := utils.GetInodeByPath(global.CurrentUser.DiskName, "/users.txt", global.CurrentUser.PartitionId)
	if err != nil {
		return "", err
	}

	fmt.Println("Inode found at index:", number)

	return strconv.Itoa(number), nil
}

func createGroup(commandParams *MkgrpCommand) error {

	return nil
}