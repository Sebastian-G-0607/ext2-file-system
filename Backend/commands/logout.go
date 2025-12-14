package commands

import (
	global "Backend/global"
	"fmt"
)

func ParseLogoutCommand(parts []string) (string, error) {
	// no se esperan parámetros para el comando logout
	if len(parts) > 0 {
		return "", fmt.Errorf("logout command does not accept parameters")
	}

	// verificar si hay un usuario logueado
	if global.CurrentUser.Username == "" {
		return "", fmt.Errorf("no user is currently logged in")
	}

	// cerrar sesión del usuario actual
	loggedOutUser := global.CurrentUser.Username
	global.CurrentUser = global.LoggedInUser{}
	global.CurrentUser.Print()

	return fmt.Sprintf("logout -> user %s successfully logged out", loggedOutUser), nil
}
