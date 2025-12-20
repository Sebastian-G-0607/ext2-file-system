package analyzer

import (
	commands "Backend/commands"
	"errors"
	"fmt"
	"strings"
)

func Lexer(input string) (string, error) {

	// dividir la entrada en tokens
	tokens := strings.Fields(input)

	if len(tokens) == 0 {
		return "", errors.New("no se recibió ningún comando válido")
	}

	switch tokens[0] {
		case "mkdisk":
			res, err := commands.ParseMkdiskCommand(tokens[1:])
			return res, err
		case "rmdisk":
			res, err := commands.ParseRmdiskCommand(tokens[1:])
			return res, err
		case "fdisk":
			res, err := commands.ParseFdiskCommand(tokens[1:])
			return res, err
		case "mount":
			res, err := commands.ParseMountCommand(tokens[1:])
			return res, err
		case "mounted":
			res, err := commands.ParseMountedCommand()
			return res, err
		case "show":
			res, err := commands.ParseShowCommand()
			return res, err
		case "mkfs":
			res, err := commands.ParseMkfsCommand(tokens[1:])
			return res, err
		case "cat":
			res, err := commands.ParseCatCommand(tokens[1:])
			return res, err
		case "login":
			res, err := commands.ParseLoginCommand(tokens[1:])
			return res, err
		case "logout":
			res, err := commands.ParseLogoutCommand(tokens[1:])
			return res, err
		case "mkgrp":
			res, err := commands.ParseMkgrpCommand(tokens[1:])
			return res, err
		case "mkusr":
			res, err := commands.ParseMkusrCommand(tokens[1:])
			return res, err
		case "mkfile":
			res, err := commands.ParseMkfileCommand(tokens[1:])
			return res, err
		case "mkdir":
			res, err := commands.ParseMkdirCommand(tokens[1:])
			return res, err
		case "rep":
			res, err := commands.ParseRepCommand(tokens[1:])
			return res, err
		default:
			// Si el comando no es reconocido, devuelve un error
			return "", fmt.Errorf("unknown command: %s", tokens[0])
	}
}
