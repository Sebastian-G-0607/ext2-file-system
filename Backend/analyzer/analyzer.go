package analyzer

import (
	commands "Backend/commands"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
			fmt.Println("Se reconoció el comando mkfs")
			return input, nil
		case "cat":
			fmt.Println("Se reconoció el comando cat")
			return input, nil
		case "login":
			fmt.Println("Se reconoció el comando login")
			return input, nil
		case "logout":
			fmt.Println("Se reconoció el comando logout")
			return input, nil
		case "mkgrp":
			fmt.Println("Se reconoció el comando mkgrp")
			return input, nil
		case "mkusr":
			fmt.Println("Se reconoció el comando mkusr")
			return input, nil
		case "mkfile":
			fmt.Println("Se reconoció el comando mkfile")
			return input, nil
		case "mkdir":
			fmt.Println("Se reconoció el comando mkdir")
			return input, nil
		case "rep":
			fmt.Println("Se reconoció el comando rep")
			return input, nil
		case "clear":
			// Crea un comando para limpiar la terminal
			cmd := exec.Command("clear")
			cmd.Stdout = os.Stdout
			err := cmd.Run()
			if err != nil {
				return "", errors.New("error al limpiar la terminal")
			}
			return "", nil // Devuelve nil si el comando se ejecutó correctamente
		default:
			// Si el comando no es reconocido, devuelve un error
			return "", fmt.Errorf("comando desconocido: %s", tokens[0])
	}
}
