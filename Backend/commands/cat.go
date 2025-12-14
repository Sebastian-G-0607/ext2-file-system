package commands

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type CatCommand struct {
	files []string
}

func ParseCatCommand(parts []string) (string, error) {
	commandParams := &CatCommand{}

	parameters := strings.Join(parts, " ")

	re := regexp.MustCompile(`(?i)-file[0-9]=[^\s]+|-file[0-9]="[^"]+"`)

	matches := re.FindAllString(parameters, -1)

	if len(matches) != len(parts) {
		for _, token := range parts {
			if !re.MatchString(token) {
				return "", fmt.Errorf("unrecognized parameter: %s", token)
			}
		}
	}

	for i, match := range matches {
		kv := strings.SplitN(match, "=", 2)

		if len(kv) != 2 {
			return "", fmt.Errorf("invalid parameter format: %s", match)
		}
		param, value := strings.ToLower(kv[0]), kv[1]

		if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
			value = strings.Trim(value, "\"")
		}

		// extraer número de 'fileN' y validar que coincida con el índice (i+1)
		cleaned := strings.TrimSpace(param)
		if strings.HasPrefix(cleaned, "-") {
			cleaned = strings.TrimPrefix(cleaned, "-")
		}

		// buscar dígito en fileN
		reNum := regexp.MustCompile(`(?i)^file(\d+)$`)
		sub := reNum.FindStringSubmatch(cleaned)
		if len(sub) < 2 {
			return "", fmt.Errorf("invalid file parameter name: %s", param)
		}

		num, err := strconv.Atoi(sub[1])
		if err != nil {
			return "", fmt.Errorf("invalid file index in parameter %s: %v", param, err)
		}

		if num != i+1 {
			return "", fmt.Errorf("parameter index mismatch: expected file%d at position %d, got %s", i+1, i, param)
		}

		commandParams.files = append(commandParams.files, value)
	}

	return "command cat", nil
}
