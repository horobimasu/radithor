package persistence

import (
	"fmt"
	"os"
	"path/filepath"

	"radithor/utils"

	"golang.org/x/sys/windows"
)

func AddToStartupFolder(theFilePath string) error {
	path, err := windows.GetCurrentProcessToken().KnownFolderPath(windows.FOLDERID_Startup, 0)
	if err != nil {
		return err
	}

	fileName := fmt.Sprintf("%s.lnk", getPersistenceName(_PERSISTENCE_NAME_STARTUP))

	return utils.CreateShortcut(utils.Shortcut{
		ShortcutPath: filepath.Join(path, fileName),
		Target:       theFilePath,
		IconPath:     theFilePath,
	})
}

func RemoveFromStartupFolder() error {
	path, err := windows.GetCurrentProcessToken().KnownFolderPath(windows.FOLDERID_Startup, 0)
	if err != nil {
		return err
	}

	fileName := fmt.Sprintf("%s.lnk", getPersistenceName(_PERSISTENCE_NAME_STARTUP))
	return os.Remove(filepath.Join(path, fileName))
}
